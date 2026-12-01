package writeattribution

import (
	"encoding/binary"
	"io"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxCronWriteTasks = 40

type CronWrite struct {
	Name       string `json:"name"`
	Bytes      uint64 `json:"bytes"`
	SSDBytes   uint64 `json:"ssd_bytes"`
	SSDSampled bool   `json:"ssd_sampled"`
}

type cronProcess struct {
	parent, start, ownName string
}

type cronIdentity struct {
	start, name string
	direct      bool
	lastWrite   time.Time
	writeBytes  uint64
}

type cronThread struct {
	start, bytes, cancelled uint64
}

type cronWriteBucket struct {
	minute time.Time
	rows   map[string]CronWrite
}

type cronWriteMeter struct {
	// Baselines are owned by the sampler. The API reads only the history.
	at         time.Time
	bootTick   uint64
	clockHz    uint64
	lastLookup time.Time
	groups     []string
	deviceID   string
	processes  map[string]cronIdentity
	threads    map[string]cronThread
	mu         sync.Mutex
	history    []cronWriteBucket
}

func (m *Monitor) SampleCronWrites(now time.Time) {
	proc, disk := attributionProcRoot(m.procRoot), m.diskDirectory()
	m.cronWrites.sample(proc, disk, now)
}

func (m *Monitor) CronTaskWrites() []CronWrite {
	return m.cronWrites.snapshot(time.Now())
}

func (m *cronWriteMeter) sample(proc, disk string, now time.Time) {
	if now.Sub(m.lastLookup) >= time.Minute {
		m.groups = findCronGroups(filepath.Join(proc, "1", "root", "sys", "fs", "cgroup"))
		m.lastLookup = now
	}
	if m.clockHz == 0 {
		m.clockHz = readClockHz(filepath.Join(proc, "self", "auxv"))
	}
	diskID := readText(filepath.Join(disk, "dev"))
	diskIdentity := diskID + ":" + readText(filepath.Join(disk, "diskseq"))
	if diskIdentity != m.deviceID {
		// Flush estimates for the previous physical device if it is replaced.
		m.mu.Lock()
		m.history = nil
		m.mu.Unlock()
		m.at = time.Time{}
		m.deviceID = diskIdentity
	}
	ids := physicalDiskIDs(disk, diskID)
	processes := readCronProcesses(proc, m.groups)
	identities := make(map[string]cronIdentity, len(processes))
	threads := make(map[string]cronThread)
	rows := make(map[string]CronWrite)
	elapsed := now.Sub(m.at)
	comparable := elapsed > 0 && elapsed <= 12*time.Second
	for pid, p := range processes {
		name := cronJobName(pid, processes, m.processes)
		if name == "" {
			continue
		}
		dir := filepath.Join(proc, pid)
		threadDir := filepath.Join(dir, "task")
		var delta uint64
		measured := false
		current := make(map[string]cronThread)
		entries, _ := os.ReadDir(threadDir)
		for _, t := range entries {
			tid := t.Name()
			thread := filepath.Join(threadDir, tid)
			start, err := strconv.ParseUint(startTime(readText(filepath.Join(thread, "stat"))), 10, 64)
			bytes, cancelled, ok := processWriteBytes(readText(filepath.Join(thread, "io")))
			if err != nil || !ok {
				continue
			}
			key := pid + "/" + tid
			counter := cronThread{start: start, bytes: bytes, cancelled: cancelled}
			current[key] = counter
			if !comparable {
				continue
			}
			net, observed := cronThreadDelta(counter, m.threads[key], m.bootTick)
			delta += net
			measured = measured || observed
		}
		old := m.processes[pid]
		identity := cronIdentity{name: name, start: p.start}
		if old.start == p.start && old.name == name {
			identity.lastWrite, identity.writeBytes = old.lastWrite, old.writeBytes
		}
		if delta > 0 {
			identity.lastWrite, identity.writeBytes = now, delta
		}
		// Descriptor evidence is only sampled for writers and previously
		// verified processes. This preserves an idle process's verification.
		if len(ids) > 0 && (delta > 0 || old.direct || old.start != p.start) {
			_, identity.direct = inspectFiles(dir, ids, nil)
		}
		if startTime(readText(filepath.Join(dir, "stat"))) != p.start {
			continue
		}
		identities[pid] = identity
		for key, counter := range current {
			threads[key] = counter
		}
		if measured {
			row := rows[name]
			row.Name = name
			row.Bytes += delta
			if old.start == p.start && old.name == name && old.direct && identity.direct {
				row.SSDBytes += delta
				row.SSDSampled = true
			}
			rows[name] = row
		}
	}
	m.mu.Lock()
	m.processes = identities
	m.mu.Unlock()
	m.threads, m.at = threads, now
	m.bootTick = readBootTick(filepath.Join(proc, "uptime"), m.clockHz)
	m.record(now, rows)
}

func cronThreadDelta(current, previous cronThread, lastBootTick uint64) (uint64, bool) {
	if current.start != previous.start || previous.start == 0 {
		if lastBootTick == 0 || current.start <= lastBootTick {
			return 0, false
		}
		previous = cronThread{}
	}
	if current.bytes < previous.bytes || current.cancelled < previous.cancelled {
		return 0, false
	}
	total, cancelled := current.bytes-previous.bytes, current.cancelled-previous.cancelled
	if cancelled >= total {
		return 0, true
	}
	return total - cancelled, true
}

func findCronGroups(root string) []string {
	var groups []string
	_ = filepath.WalkDir(root, func(dir string, item fs.DirEntry, err error) error {
		if err != nil || !item.IsDir() {
			return nil
		}
		base := filepath.Base(dir)
		if base == "cron.service" || base == "crond.service" {
			groups = append(groups, dir)
			return filepath.SkipDir
		}
		return nil
	})
	return groups
}

func readCronProcesses(proc string, groups []string) map[string]cronProcess {
	pids := make(map[string]bool)
	for _, group := range groups {
		_ = filepath.WalkDir(group, func(dir string, item fs.DirEntry, err error) error {
			if err != nil || !item.IsDir() {
				return nil
			}
			for _, pid := range strings.Fields(readText(filepath.Join(dir, "cgroup.procs"))) {
				if _, err := strconv.ParseUint(pid, 10, 32); err == nil {
					pids[pid] = true
				}
			}
			return nil
		})
	}
	out := make(map[string]cronProcess, len(pids))
	for pid := range pids {
		dir := filepath.Join(proc, pid)
		parent, start := processIdentity(readText(filepath.Join(dir, "stat")))
		if start == "" {
			continue
		}
		comm := readText(filepath.Join(dir, "comm"))
		switch strings.ToLower(comm) {
		case "cron", "crond", "crond.sh":
			// Accounting begins at the launched job, not the scheduler.
			continue
		}
		args := strings.Split(strings.TrimRight(readText(filepath.Join(dir, "cmdline")), "\x00"), "\x00")
		name := cronProcessName(args)
		if name == "" && safeName.MatchString(comm) {
			name = comm
		}
		out[pid] = cronProcess{parent: parent, start: start, ownName: name}
	}
	return out
}

func cronProcessName(args []string) string {
	if len(args) >= 3 {
		switch path.Base(args[0]) {
		case "sh", "ash", "bash", "dash", "zsh":
			if strings.HasPrefix(args[1], "-") && strings.HasSuffix(args[1], "c") {
				return taskName(strings.Fields(args[2]))
			}
		}
	}
	return taskName(args)
}

func cronJobName(pid string, processes map[string]cronProcess, previous map[string]cronIdentity) string {
	p := processes[pid]
	if old := previous[pid]; old.start == p.start {
		return old.name
	}
	name := p.ownName
	for i := 0; i < 64; i++ {
		parent, ok := processes[p.parent]
		if !ok {
			break
		}
		if old := previous[p.parent]; old.start == parent.start {
			if old.name != "" {
				return old.name
			}
		}
		if parent.ownName != "" && !isCronShell(parent.ownName) {
			name = parent.ownName
		}
		p = parent
	}
	return name
}

func isCronShell(name string) bool {
	switch name {
	case "sh", "ash", "bash", "dash", "zsh":
		return true
	}
	return false
}

func readClockHz(file string) uint64 {
	f, err := os.Open(file)
	if err != nil {
		return 0
	}
	defer f.Close()
	width := strconv.IntSize / 8
	entry := make([]byte, 2*width)
	word := func(p []byte) uint64 {
		if width == 4 {
			return uint64(binary.NativeEndian.Uint32(p))
		}
		return binary.NativeEndian.Uint64(p)
	}
	for i := 0; i < 128; i++ {
		if _, err := io.ReadFull(f, entry); err != nil || word(entry) == 0 {
			break
		}
		if word(entry) == 17 { // AT_CLKTCK from Linux auxv
			return word(entry[width:])
		}
	}
	return 0
}

func readBootTick(file string, hz uint64) uint64 {
	fields := strings.Fields(readText(file))
	if hz == 0 || len(fields) == 0 {
		return 0
	}
	uptime, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || math.IsNaN(uptime) || math.IsInf(uptime, 0) || uptime < 0 {
		return 0
	}
	return uint64(math.Floor(uptime * float64(hz)))
}

func (m *cronWriteMeter) record(now time.Time, rows map[string]CronWrite) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := now.Add(-window)
	for len(m.history) > 0 && m.history[0].minute.Before(cutoff) {
		m.history[0] = cronWriteBucket{}
		m.history = m.history[1:]
	}
	if len(rows) == 0 {
		return
	}
	minute := now.Truncate(time.Minute)
	if len(m.history) == 0 || !m.history[len(m.history)-1].minute.Equal(minute) {
		m.history = append(m.history, cronWriteBucket{minute: minute, rows: make(map[string]CronWrite)})
	}
	bucket := m.history[len(m.history)-1].rows
	addCronWrites(bucket, rows)
	if len(bucket) > maxCronWriteTasks {
		for _, row := range rankedCronWrites(bucket)[maxCronWriteTasks:] {
			delete(bucket, row.Name)
		}
	}
}

func addCronWrites(dst, src map[string]CronWrite) {
	for key, row := range src {
		old := dst[key]
		row.Bytes += old.Bytes
		row.SSDBytes += old.SSDBytes
		row.SSDSampled = row.SSDSampled || old.SSDSampled
		dst[key] = row
	}
}

func rankedCronWrites(rows map[string]CronWrite) []CronWrite {
	out := make([]CronWrite, 0, len(rows))
	for _, row := range rows {
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (m *cronWriteMeter) snapshot(now time.Time) []CronWrite {
	m.mu.Lock()
	defer m.mu.Unlock()
	rows := make(map[string]CronWrite)
	cutoff := now.Add(-window)
	for _, bucket := range m.history {
		if !bucket.minute.Before(cutoff) {
			addCronWrites(rows, bucket.rows)
		}
	}
	out := rankedCronWrites(rows)
	return out[:min(len(out), maxCronWriteTasks)]
}
