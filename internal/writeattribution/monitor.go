// Package writeattribution measures writes on one physical SSD and retains a
// rolling window of block/cgroup deltas and separately labeled process evidence.
package writeattribution

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"emmcguard/internal/diskstats"
)

const (
	window      = 24 * time.Hour
	maxInterval = 2 * time.Minute
	detailLimit = 24
)

type Writer struct {
	Name  string     `json:"name"`
	Group string     `json:"group,omitempty"`
	Bytes uint64     `json:"bytes"`
	Files []fileHint `json:"active_files,omitempty"`
}

type DeviceWriteSample struct {
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Seconds float64   `json:"seconds"`
	Bytes   uint64    `json:"bytes"`
	BPS     float64   `json:"bps"`
	Writers []Writer  `json:"writers,omitempty"`
}

type Snapshot struct {
	VirtualDisks         []VMDisk           `json:"virtual_disks,omitempty"`
	VMNote               string             `json:"vm_note,omitempty"`
	VMAt                 time.Time          `json:"vm_at"`
	Device               string             `json:"device,omitempty"`
	GeneratedAt          time.Time          `json:"generated_at"`
	Available            bool               `json:"available"`
	Note                 string             `json:"note,omitempty"`
	DeviceSeconds        int                `json:"device_seconds"`
	CgroupSeconds        int                `json:"cgroup_seconds"`
	ProcessSeconds       int                `json:"process_seconds"`
	DeviceBytes          uint64             `json:"device_bytes"`
	AttributedBytes      uint64             `json:"attributed_bytes"`
	OtherAttributedBytes uint64             `json:"other_attributed_bytes"`
	UnattributedBytes    uint64             `json:"unattributed_bytes"`
	ExcessBytes          uint64             `json:"excess_bytes"`
	GroupWriters         []Writer           `json:"group_writers"`
	ProcessWriters       []Writer           `json:"process_writers"`
	DockerWrites         []DockerWrite      `json:"docker_writes"`
	DockerRecentSeconds  int                `json:"docker_recent_seconds"`
	RecentDeviceWrite    *DeviceWriteSample `json:"recent_device_write,omitempty"`
}

type sample struct {
	at        time.Time
	id        string
	sectors   uint64
	groups    map[string]groupCounter
	groupsOK  bool
	processes map[string]procCounter
	processOK bool
}

type interval struct {
	from, to            time.Time
	device, attributed  uint64
	gap, excess         uint64
	cgroupOK, processOK bool
	groups, processes   map[string]Writer
	containers          map[string]Writer
}

type Monitor struct {
	device, procRoot, sysRoot, hintDir string
	// Sample is called by a single background worker. Only the rolling results
	// are shared with the HTTP handler.
	previous            sample
	lastID              string
	mu                  sync.Mutex
	history             []interval
	active              map[string]Writer
	at                  time.Time
	note                string
	cronWrites          cronWriteMeter
	cronTrace           cronTraceMeter
	vm                  vmMeter
	docker              dockerNames
	dockerRecent        map[string]Writer
	dockerRecentSeconds int
	recentDeviceWrite   *DeviceWriteSample
}

func New(procRoot, sysRoot, device, hintDir string) (*Monitor, error) {
	device = strings.TrimPrefix(strings.TrimSpace(device), "/dev/")
	if device == "" {
		return nil, nil
	}
	if !physicalSSD.MatchString(device) {
		return nil, fmt.Errorf("写入归因需要整块 NVMe 或 SATA SSD 设备名，例如 nvme0n1 或 sda")
	}
	if hintDir != "" && !path.IsAbs(hintDir) {
		return nil, fmt.Errorf("写入归因的路径线索需要宿主机绝对路径")
	}
	if hintDir != "" {
		hintDir = path.Clean(hintDir)
	}
	return &Monitor{device: device, procRoot: procRoot, sysRoot: sysRoot, hintDir: hintDir}, nil
}

func (m *Monitor) Sample(includeProcesses bool) {
	now := time.Now()
	raw, err := diskstats.ReadRaw(m.procRoot)
	disk := m.diskDirectory()
	stat, ok := raw[m.device]
	if err != nil || !ok || readText(filepath.Join(disk, "queue", "rotational")) != "0" ||
		readText(filepath.Join(disk, "dev")) != stat.DeviceID {
		m.record(sample{at: now}, nil, "等待可识别的整块非旋转磁盘，检查设备名及 /proc、/sys 的可见性。")
		return
	}
	if _, err := os.Stat(filepath.Join(disk, "device")); err != nil {
		m.record(sample{at: now}, nil, "无法验证此块设备的物理设备路径。")
		return
	}

	current := sample{
		at: now, id: stat.DeviceID + ":" + readText(filepath.Join(disk, "diskseq")),
		sectors: stat.SectorsWritten,
	}
	proc := attributionProcRoot(m.procRoot)
	// Use PID 1's root within the host PID namespace so a container's private
	// cgroup mount does not hide sibling containers. No Docker socket is needed.
	groupsRoot := filepath.Join(proc, "1", "root", "sys", "fs", "cgroup")
	if includeProcesses && (m.vm.device != current.id || now.Sub(m.vm.at) >= time.Minute) {
		rows, note := vmCounters(proc, partitionDeviceIDs(disk, stat.DeviceID))
		m.mu.Lock()
		m.vm.record(now, current.id, current.sectors, rows, note)
		m.mu.Unlock()
	}
	current.groups, current.groupsOK = readGroups(groupsRoot, stat.DeviceID)
	m.docker.resolve(proc, current.groups, now)
	var processes []candidate
	if includeProcesses {
		ids := partitionDeviceIDs(disk, stat.DeviceID)
		var hints []pathHint
		if m.hintDir != "" {
			hints = resolveHints(readMounts(filepath.Join(proc, "1")), m.hintDir)
		}
		previous := m.previous.processes
		if !comparable(m.previous, current) {
			previous = nil
		}
		var readable int
		current.processes, processes, readable = readProcesses(proc, previous, ids, hints)
		current.processOK = readable > 0
	}
	m.record(current, processes, "")
}

func (m *Monitor) diskDirectory() string {
	sys := m.sysRoot
	if sys == "" {
		sys = "/sys"
	} else if _, err := os.Stat(sys); err != nil && sys == "/host/sys" {
		sys = "/sys"
	}
	return filepath.Join(sys, "block", m.device)
}

func partitionDeviceIDs(disk, deviceID string) map[string]bool {
	if deviceID == "" {
		return nil
	}
	ids := map[string]bool{deviceID: true}
	parts, _ := os.ReadDir(disk)
	for _, p := range parts {
		part := filepath.Join(disk, p.Name())
		if readText(filepath.Join(part, "partition")) != "" {
			if id := readText(filepath.Join(part, "dev")); id != "" {
				ids[id] = true
			}
		}
	}
	return ids
}

func physicalDiskIDs(disk, deviceID string) map[string]bool {
	if readText(filepath.Join(disk, "queue", "rotational")) != "0" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(disk, "device")); err != nil {
		return nil
	}
	return partitionDeviceIDs(disk, deviceID)
}

func comparable(old, cur sample) bool {
	elapsed := cur.at.Sub(old.at)
	return cur.id != "" && old.id == cur.id && cur.sectors >= old.sectors &&
		elapsed > 0 && elapsed <= maxInterval
}

func (m *Monitor) record(current sample, processes []candidate, note string) {
	old := m.previous
	m.previous = current
	m.mu.Lock()
	defer m.mu.Unlock()
	m.at, m.note = current.at, note
	m.active = nil
	m.dockerRecent, m.dockerRecentSeconds = nil, 0
	m.recentDeviceWrite = nil
	if current.id != "" {
		if m.lastID != "" && m.lastID != current.id {
			m.history = nil
		}
		m.lastID = current.id
	}
	cutoff := current.at.Add(-window)
	for len(m.history) > 0 && m.history[0].from.Before(cutoff) {
		m.history[0] = interval{}
		m.history = m.history[1:]
	}
	if !comparable(old, current) {
		return
	}
	item := interval{
		from: old.at, to: current.at,
		device:    (current.sectors - old.sectors) * 512,
		cgroupOK:  old.groupsOK && current.groupsOK,
		processOK: old.processOK && current.processOK,
	}
	seconds := item.to.Sub(item.from).Seconds()
	recentDevice := &DeviceWriteSample{
		From: item.from, To: item.to, Seconds: seconds,
		Bytes: item.device, BPS: float64(item.device) / seconds,
	}
	m.recentDeviceWrite = recentDevice
	if item.cgroupOK {
		groupDeltas := make(map[string]Writer)
		recent := make(map[string]Writer)
		item.containers = make(map[string]Writer)
		for key, counter := range current.groups {
			prior, ok := old.groups[key]
			if !ok || !os.SameFile(prior.file, counter.file) || counter.bytes < prior.bytes {
				continue
			}
			delta := counter.bytes - prior.bytes
			if delta > 0 {
				item.attributed += delta
				row := Writer{Name: counter.label, Bytes: delta}
				if counter.dockerName != "" {
					row.Name, row.Group = counter.dockerName, counter.label
				}
				groupDeltas[key] = row
			}
			if id := counter.dockerID; id != "" {
				row := recent[id]
				row.Bytes += delta
				if counter.dockerName != "" {
					row.Name = counter.dockerName
				}
				recent[id] = row
				if row.Bytes > 0 {
					item.containers[id] = row
				}
			}
		}
		m.dockerRecent, m.dockerRecentSeconds = recent, int(item.to.Sub(item.from).Seconds())
		item.groups = limited(groupDeltas)
		recentDevice.Writers = topWriters(item.groups, 5)
	}
	if item.processOK {
		item.processes = make(map[string]Writer)
		m.active = make(map[string]Writer)
		for _, d := range processes {
			if d.key == "" || (d.estimated == 0 && len(d.files) == 0) {
				continue
			}
			if d.estimated > 0 {
				row := item.processes[d.key]
				row.Name, row.Group = d.name, d.group
				row.Bytes += d.estimated
				item.processes[d.key] = row
			}
			if len(d.files) > 0 {
				row := m.active[d.key]
				row.Name, row.Group = d.name, d.group
				seen := make(map[string]bool)
				for _, f := range row.Files {
					seen[f.Path] = true
				}
				for _, f := range d.files {
					if len(row.Files) == 5 {
						break
					}
					if !seen[f.Path] {
						row.Files = append(row.Files, f)
						seen[f.Path] = true
					}
				}
				m.active[d.key] = row
			}
		}
	}
	if item.device >= item.attributed {
		item.gap = item.device - item.attributed
	} else {
		item.excess = item.attributed - item.device
	}
	if n := len(m.history); n > 0 {
		last := &m.history[n-1]
		// Coalesce foreground samples into minute buckets without cancelling
		// positive and negative discrepancies measured in separate samples.
		if last.to.Equal(item.from) && last.from.Truncate(time.Minute).Equal(item.from.Truncate(time.Minute)) &&
			writeWindowStart(last.to).Equal(writeWindowStart(item.to)) &&
			last.cgroupOK == item.cgroupOK && last.processOK == item.processOK {
			last.to = item.to
			last.device += item.device
			last.attributed += item.attributed
			last.gap += item.gap
			last.excess += item.excess
			accumulate(last.groups, item.groups)
			last.groups = limited(last.groups)
			accumulate(last.processes, item.processes)
			last.processes = limited(last.processes)
			accumulate(last.containers, item.containers)
			return
		}
	}
	m.history = append(m.history, item)
}

func attributionProcRoot(procRoot string) string {
	if procRoot == "" {
		return "/proc"
	}
	if _, err := os.Stat(filepath.Join(procRoot, "1")); err != nil && procRoot == "/host/proc" {
		return "/proc"
	}
	return procRoot
}

func limited(rows map[string]Writer) map[string]Writer {
	if len(rows) <= detailLimit {
		return rows
	}
	ranked := rank(rows)
	for _, key := range ranked[detailLimit:] {
		delete(rows, key)
	}
	return rows
}

func rank(rows map[string]Writer) []string {
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if rows[a].Bytes != rows[b].Bytes {
			return rows[a].Bytes > rows[b].Bytes
		}
		return a < b
	})
	return keys
}

func accumulate(dst, src map[string]Writer) {
	for key, row := range src {
		previous := dst[key]
		row.Bytes += previous.Bytes
		if row.Name == "" {
			row.Name = previous.Name
		}
		if row.Group == "" && previous.Group != "" && row.Name == previous.Group {
			row.Name, row.Group = previous.Name, previous.Group
		}
		dst[key] = row
	}
}

func (m *Monitor) Snapshot(includeProcesses bool) Snapshot {
	return m.snapshot(time.Now(), includeProcesses)
}

func (m *Monitor) snapshot(now time.Time, includeProcesses bool) Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := Snapshot{Device: m.device, GeneratedAt: m.at, Note: m.note}
	if includeProcesses {
		out.VMAt, out.VMNote = m.vm.at, m.vm.note
		out.VirtualDisks = m.vm.snapshot(now)
	} else {
		out.VMNote = "进程采集已关闭。"
	}
	groups, processes := make(map[string]Writer), make(map[string]Writer)
	containers := make(map[string]Writer)
	var deviceTime, cgroupTime, processTime time.Duration
	for _, item := range m.history {
		if item.from.Before(now.Add(-window)) {
			continue
		}
		duration := item.to.Sub(item.from)
		deviceTime += duration
		out.DeviceBytes += item.device
		out.AttributedBytes += item.attributed
		out.UnattributedBytes += item.gap
		out.ExcessBytes += item.excess
		if item.cgroupOK {
			cgroupTime += duration
		}
		accumulate(groups, item.groups)
		accumulate(containers, item.containers)
		if includeProcesses && item.processOK {
			processTime += duration
			accumulate(processes, item.processes)
		}
	}
	out.DeviceSeconds, out.CgroupSeconds = int(deviceTime.Seconds()), int(cgroupTime.Seconds())
	out.ProcessSeconds = int(processTime.Seconds())
	out.Available = deviceTime > 0
	if now.Sub(m.at) > maxInterval && !m.at.IsZero() {
		out.Note = "最新采样已超过两分钟。"
	} else if out.Note == "" && !out.Available {
		out.Note = "等待两次有效采样建立基线。"
	}
	for i, key := range rank(groups) {
		if i == 10 {
			break
		}
		out.GroupWriters = append(out.GroupWriters, groups[key])
		out.OtherAttributedBytes += groups[key].Bytes
	}
	out.OtherAttributedBytes = out.AttributedBytes - out.OtherAttributedBytes
	if now.Sub(m.at) <= maxInterval {
		out.RecentDeviceWrite = m.recentDeviceWrite
		out.DockerRecentSeconds = m.dockerRecentSeconds
		for id, recent := range m.dockerRecent {
			row := containers[id]
			if recent.Name != "" {
				row.Name = recent.Name
			}
			containers[id] = row
		}
	}
	for _, id := range rank(containers) {
		row := containers[id]
		write := DockerWrite{ID: id, Name: row.Name, Bytes: row.Bytes}
		if recent, ok := m.dockerRecent[id]; ok && out.DockerRecentSeconds > 0 {
			write.RecentBytes = &recent.Bytes
		}
		out.DockerWrites = append(out.DockerWrites, write)
	}
	if includeProcesses {
		if now.Sub(m.at) <= maxInterval {
			for key, row := range m.active {
				row.Bytes = processes[key].Bytes
				processes[key] = row
			}
		}
		for i, key := range rank(processes) {
			if i >= 10 && len(processes[key].Files) == 0 {
				continue
			}
			out.ProcessWriters = append(out.ProcessWriters, processes[key])
		}
	}
	return out
}
