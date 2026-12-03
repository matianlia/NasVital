package writeattribution

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	traceBucketLimit  = 48
	traceProcessLimit = 128
	traceDisplayRows  = 20
	traceFS           = "/sys/kernel/tracing"
)

type CronTrace struct {
	Status              string             `json:"status"`
	Mode                string             `json:"mode,omitempty"`
	Since               *time.Time         `json:"since,omitempty"`
	Bytes               uint64             `json:"bytes"`
	SelectedBytes       uint64             `json:"selected_bytes"`
	UnmappedBytes       uint64             `json:"unmapped_bytes"`
	OmittedBytes        uint64             `json:"omitted_bytes"`
	LostEvents          uint64             `json:"lost_events"`
	Rows                []CronTraceRow     `json:"rows,omitempty"`
	Processes           []CronTraceProcess `json:"processes,omitempty"`
	ProcessOmittedBytes uint64             `json:"process_omitted_bytes"`
}

type CronTraceProcess struct {
	Name          string    `json:"name"`
	Executable    string    `json:"executable,omitempty"`
	Parent        string    `json:"parent,omitempty"`
	PID           uint32    `json:"pid"`
	At            time.Time `json:"at"`
	Bytes         uint64    `json:"bytes"`
	SelectedBytes uint64    `json:"selected_bytes"`
	OtherBytes    uint64    `json:"other_bytes"`
	UnknownBytes  uint64    `json:"unknown_bytes"`
	Writes        uint64    `json:"writes"`
}

type CronTraceRow struct {
	Process    string    `json:"process"`
	Executable string    `json:"executable,omitempty"`
	Parent     string    `json:"parent"`
	Path       string    `json:"path"`
	Device     string    `json:"device"`
	Selected   bool      `json:"selected"`
	Bytes      uint64    `json:"bytes"`
	Writes     uint64    `json:"writes"`
	PID        uint32    `json:"pid"`
	At         time.Time `json:"at"`
}

type traceKey struct {
	process, executable, parent, path, device string
	selected                                  bool
}

type traceProcessKey struct {
	name, executable string
}

type traceBucket struct {
	at                                       time.Time
	rows                                     map[traceKey]CronTraceRow
	bytes, selected, unmapped, omitted, lost uint64
	processes                                map[traceProcessKey]CronTraceProcess
	processOmitted                           uint64
}

type cronTraceMeter struct {
	mu           sync.Mutex
	status, mode string
	since        time.Time
	buckets      []traceBucket
}

func (m *cronTraceMeter) setStatus(status, mode string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if status == "running" && m.status != "running" {
		m.since = time.Now()
	}
	if status == "disabled" {
		m.since, m.buckets = time.Time{}, nil
	}
	m.status, m.mode = status, mode
}

func (m *cronTraceMeter) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.since, m.buckets = time.Time{}, nil
}

func (m *cronTraceMeter) prune(now time.Time) {
	cutoff := now.Add(-window)
	for len(m.buckets) > 0 && !m.buckets[0].at.Add(writeWindowWidth).After(cutoff) {
		m.buckets[0] = traceBucket{}
		m.buckets = m.buckets[1:]
	}
}

func (m *cronTraceMeter) record(now time.Time, row CronTraceRow, lost uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prune(now)
	at := now.Truncate(writeWindowWidth)
	if n := len(m.buckets); n == 0 || !m.buckets[n-1].at.Equal(at) {
		m.buckets = append(m.buckets, traceBucket{at: at, rows: make(map[traceKey]CronTraceRow), processes: make(map[traceProcessKey]CronTraceProcess)})
	}
	b := &m.buckets[len(m.buckets)-1]
	b.lost += lost
	if row.Bytes == 0 {
		return
	}
	b.bytes += row.Bytes
	if row.Selected {
		b.selected += row.Bytes
	} else {
		b.unmapped += row.Bytes
	}
	b.recordProcess(now, row)
	key := traceKey{row.Process, row.Executable, row.Parent, row.Path, row.Device, row.Selected}
	prior, exists := b.rows[key]
	if !exists && len(b.rows) >= traceBucketLimit {
		var smallest traceKey
		bytes := row.Bytes
		for saved, previous := range b.rows {
			if previous.Bytes < bytes {
				smallest, bytes = saved, previous.Bytes
			}
		}
		b.omitted += bytes
		if bytes == row.Bytes {
			return
		}
		delete(b.rows, smallest)
	}
	row.At, row.Bytes, row.Writes = now, row.Bytes+prior.Bytes, prior.Writes+1
	b.rows[key] = row
}

func (b *traceBucket) recordProcess(now time.Time, row CronTraceRow) {
	key := traceProcessKey{row.Process, row.Executable}
	p, tracked := b.processes[key]
	if !tracked && len(b.processes) >= traceProcessLimit {
		b.processOmitted += row.Bytes
		return
	}
	p.Name, p.Executable, p.Parent = row.Process, row.Executable, row.Parent
	p.At, p.PID = now, row.PID
	p.Bytes += row.Bytes
	p.Writes++
	switch {
	case row.Selected:
		p.SelectedBytes += row.Bytes
	case row.Device != "" && row.Device != "0:0":
		p.OtherBytes += row.Bytes
	default:
		p.UnknownBytes += row.Bytes
	}
	b.processes[key] = p
}

func (m *cronTraceMeter) snapshot(now time.Time) CronTrace {
	return m.snapshotWindow(now, time.Time{})
}

func (m *cronTraceMeter) snapshotWindow(now, start time.Time) CronTrace {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prune(now)
	out := CronTrace{Status: m.status, Mode: m.mode}
	if out.Status == "" {
		out.Status = "starting"
	}
	if !m.since.IsZero() {
		since := m.since
		out.Since = &since
	}
	rows := make(map[traceKey]CronTraceRow)
	processes := make(map[traceProcessKey]CronTraceProcess)
	for _, b := range m.buckets {
		if !start.IsZero() && !b.at.Equal(start) {
			continue
		}
		out.Bytes += b.bytes
		out.SelectedBytes += b.selected
		out.UnmappedBytes += b.unmapped
		out.OmittedBytes += b.omitted
		out.LostEvents += b.lost
		out.ProcessOmittedBytes += b.processOmitted
		for key, process := range b.processes {
			old := processes[key]
			process.Bytes += old.Bytes
			process.Writes += old.Writes
			process.SelectedBytes += old.SelectedBytes
			process.OtherBytes += old.OtherBytes
			process.UnknownBytes += old.UnknownBytes
			processes[key] = process
		}
		for key, row := range b.rows {
			row.Bytes += rows[key].Bytes
			row.Writes += rows[key].Writes
			rows[key] = row
		}
	}
	for _, process := range processes {
		out.Processes = append(out.Processes, process)
	}
	sort.Slice(out.Processes, func(i, j int) bool {
		a, b := out.Processes[i], out.Processes[j]
		if a.Bytes != b.Bytes {
			return a.Bytes > b.Bytes
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Executable < b.Executable
	})
	if len(out.Processes) > traceDisplayRows {
		for _, process := range out.Processes[traceDisplayRows:] {
			out.ProcessOmittedBytes += process.Bytes
		}
		out.Processes = out.Processes[:traceDisplayRows]
	}
	for _, row := range rows {
		out.Rows = append(out.Rows, row)
	}
	sort.Slice(out.Rows, func(i, j int) bool {
		a, b := out.Rows[i], out.Rows[j]
		if a.Selected != b.Selected {
			return a.Selected
		}
		if a.Bytes != b.Bytes {
			return a.Bytes > b.Bytes
		}
		if !a.At.Equal(b.At) {
			return a.At.After(b.At)
		}
		return a.Path < b.Path
	})
	if len(out.Rows) > traceDisplayRows {
		for _, row := range out.Rows[traceDisplayRows:] {
			out.OmittedBytes += row.Bytes
		}
		out.Rows = out.Rows[:traceDisplayRows]
	}
	return out
}

type cronTraceTargets struct {
	groups    []string
	groupInfo []os.FileInfo
	ids       map[string]bool
	diskID    string
}

func (m *Monitor) traceTargets() cronTraceTargets {
	disk := m.diskDirectory()
	deviceID := readText(filepath.Join(disk, "dev"))
	root := filepath.Join(attributionProcRoot(m.procRoot), "1", "root", "sys", "fs", "cgroup")
	targets := cronTraceTargets{ids: physicalDiskIDs(disk, deviceID), diskID: deviceID + ":" + readText(filepath.Join(disk, "diskseq"))}
	if _, err := os.Stat(filepath.Join(root, "cgroup.controllers")); err != nil {
		return targets
	}
	for _, group := range findCronGroups(root) {
		_ = filepath.WalkDir(group, func(dir string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return nil
			}
			if info, err := entry.Info(); err == nil {
				targets.groups = append(targets.groups, dir)
				targets.groupInfo = append(targets.groupInfo, info)
			}
			return nil
		})
	}
	return targets
}

func (t cronTraceTargets) equal(other cronTraceTargets) bool {
	if t.diskID != other.diskID || len(t.groups) != len(other.groups) || len(t.ids) != len(other.ids) {
		return false
	}
	for i, group := range t.groups {
		if group != other.groups[i] || !os.SameFile(t.groupInfo[i], other.groupInfo[i]) {
			return false
		}
	}
	for id := range t.ids {
		if !other.ids[id] {
			return false
		}
	}
	return true
}

// RunCronTrace supervises an optional collector independently of HTTP requests.
// A failed probe leaves both the existing counters and process sampling usable.
func (m *Monitor) RunCronTrace(stop <-chan struct{}, enabled func() bool) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	var current cronTraceTargets
	var done <-chan struct{}
	var cancel context.CancelFunc
	var lastCheck time.Time
	stopCollector := func() {
		if done != nil {
			cancel()
			<-done
			done = nil
		}
	}
	defer stopCollector()
	for {
		if !enabled() {
			stopCollector()
			m.cronTrace.setStatus("disabled", "")
			lastCheck = time.Time{}
		} else if time.Since(lastCheck) >= 15*time.Second {
			lastCheck = time.Now()
			select {
			case <-done:
				done = nil
			default:
			}
			targets := m.traceTargets()
			if !current.equal(targets) {
				stopCollector()
				if current.diskID != targets.diskID {
					m.cronTrace.reset()
				}
				current = targets
			}
			if done == nil {
				switch {
				case len(current.ids) == 0:
					m.cronTrace.setStatus("no_disk", "")
				case len(current.groups) == 0:
					m.cronTrace.setStatus("no_group", "")
				default:
					bin, err := exec.LookPath("bpftrace")
					if err != nil {
						m.cronTrace.setStatus("missing_tool", "")
						break
					}
					ctx, stopRun := context.WithCancel(context.Background())
					cancel = stopRun
					finished := make(chan struct{})
					done = finished
					go func() {
						defer close(finished)
						defer stopRun()
						m.cronTrace.collect(ctx, bin, targets)
					}()
				}
			}
		}
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
	}
}

func (m *Monitor) CronTrace() CronTrace {
	return m.cronTrace.snapshot(time.Now())
}

func prepareTraceFS(ctx context.Context) error {
	events := filepath.Join(traceFS, "available_events")
	if _, err := os.Stat(events); err == nil {
		return nil
	}
	// Only mount in the Docker container's private mount namespace. The
	// collector reads tracefs metadata and does not need a writable mount.
	if _, err := os.Stat("/.dockerenv"); err != nil {
		return fmt.Errorf("tracefs is not visible: %w", err)
	}
	if err := exec.CommandContext(ctx, "mount", "-t", "tracefs", "-o", "ro,nosuid,nodev,noexec", "tracefs", traceFS).Run(); err != nil {
		return err
	}
	_, err := os.Stat(events)
	return err
}

func traceWriteFunctions() []string {
	functions := []string{"vfs_write"}
	f, err := os.Open(filepath.Join(traceFS, "available_filter_functions"))
	if err != nil {
		return functions
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if first, _, _ := strings.Cut(scanner.Text(), " "); first == "vfs_writev" {
			return append(functions, first)
		}
	}
	return functions
}

func (m *cronTraceMeter) collect(ctx context.Context, bin string, targets cronTraceTargets) {
	m.setStatus("starting", "")
	if err := prepareTraceFS(ctx); err != nil {
		m.setStatus("no_tracefs", "")
		return
	}
	functions := traceWriteFunctions()
	for _, fullPath := range []bool{true, false} {
		if ctx.Err() != nil || m.run(ctx, bin, targets, functions, fullPath, nil) {
			break
		}
		if len(functions) > 1 && (ctx.Err() != nil || m.run(ctx, bin, targets, functions[:1], fullPath, nil)) {
			break
		}
	}
	if ctx.Err() == nil {
		m.setStatus("unavailable", "")
	}
}

func (m *cronTraceMeter) run(ctx context.Context, bin string, targets cronTraceTargets, functions []string, fullPath bool, stderr io.Writer) bool {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-B", "line", "-f", "json", "-e", cronTraceProgram(targets.groups, functions, fullPath))
	cmd.Stderr = stderr
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return false
	}
	watchdog := time.AfterFunc(30*time.Second, cancel)
	defer watchdog.Stop()
	ready := false
	mode := "filename"
	if fullPath {
		mode = "path"
	}
	scanner := bufio.NewScanner(out)
	for scanner.Scan() {
		kind, payload, lost := decodeTraceLine(scanner.Bytes())
		switch kind {
		case "ready":
			watchdog.Reset(30 * time.Second)
			if !ready {
				ready = true
				m.setStatus("running", mode)
			}
		case "lost":
			m.record(time.Now(), CronTraceRow{}, lost)
		case "write":
			row, ok := parseTraceWrite(payload, targets.ids)
			if ok {
				m.record(time.Now(), row, 0)
			} else {
				m.record(time.Now(), CronTraceRow{}, 1)
			}
		}
	}
	cancel()
	_ = cmd.Wait()
	return ready
}

func decodeTraceLine(line []byte) (kind, payload string, lost uint64) {
	var msg struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(line, &msg) != nil {
		return "", "", 0
	}
	switch msg.Type {
	case "printf":
		if json.Unmarshal(msg.Data, &payload) != nil {
			break
		}
		if payload == "ready\n" {
			return "ready", "", 0
		}
		if value, ok := strings.CutPrefix(strings.TrimSuffix(payload, "\n"), "write\t"); ok {
			return "write", value, 0
		}
	case "lost_events":
		if json.Unmarshal(msg.Data, &lost) == nil {
			return "lost", "", lost
		}
		var data struct {
			Events uint64 `json:"events"`
		}
		if json.Unmarshal(msg.Data, &data) == nil && data.Events > 0 {
			return "lost", "", data.Events
		}
		return "lost", "", 1
	}
	return "", "", 0
}

func parseTraceWrite(payload string, targetIDs map[string]bool) (CronTraceRow, bool) {
	fields := strings.SplitN(payload, "\t", 8)
	if len(fields) != 8 {
		return CronTraceRow{}, false
	}
	pid, pidErr := strconv.ParseUint(fields[0], 10, 32)
	bytes, bytesErr := strconv.ParseUint(fields[1], 10, 64)
	dev, devErr := strconv.ParseUint(fields[2], 10, 32)
	if pidErr != nil || bytesErr != nil || devErr != nil || bytes == 0 || pid == 0 {
		return CronTraceRow{}, false
	}
	id := fmt.Sprintf("%d:%d", dev>>20, dev&((1<<20)-1))
	process, executable := fields[3], fields[5]
	if process != "" && strings.HasPrefix(executable, process) {
		process = executable
	}
	file := fields[7]
	if file == "" {
		file = fields[6]
	}
	return CronTraceRow{Process: process, Executable: executable, Parent: fields[4], Path: redactPath(file), Device: id,
		Selected: dev != 0 && targetIDs[id], PID: uint32(pid), Bytes: bytes}, true
}

func cronTraceProgram(groups, functions []string, fullPath bool) string {
	filters := make([]string, len(groups))
	for i, group := range groups {
		filters[i] = "cgroup == cgroupid(" + strconv.Quote(group) + ")"
	}
	filter := strings.Join(filters, " || ")
	var b strings.Builder
	b.WriteString(`config = { print_maps_on_exit = false; }
interval:5s { printf("ready\n"); }
`)
	if fullPath {
		// bpf_d_path is allowed on security_file_permission, but not on vfs_write.
		// Remember the path only when the hook is part of the current write.
		for _, name := range functions {
			fmt.Fprintf(&b, "fentry:%s /%s/ { @file[tid] = (uint64)args.file; }\n", name, filter)
		}
		fmt.Fprintf(&b, `fentry:security_file_permission /(%s) && (args.mask & 2) && @file[tid] == (uint64)args.file/ {
  @path[tid] = path(args.file.f_path, 512);
}
`, filter)
	}
	for _, name := range functions {
		writeExitProbe(&b, name, filter, fullPath)
	}
	return b.String()
}

func writeExitProbe(b *strings.Builder, name, filter string, fullPath bool) {
	fmt.Fprintf(b, `fexit:%s /%s/ {
  $file = args.file;
  if ((int64)retval > 0 && ($file.f_inode.i_mode & 61440) == 32768) {
    $sb = $file.f_inode.i_sb;
    $dev = (uint32)0;
    if ($sb.s_bdev != 0 && $sb.s_magic != 0x9123683e) { $dev = $sb.s_bdev.bd_dev; }
    $name = str($file.f_path.dentry.d_name.name, 256);
    $task = curtask;
    $exe = (string[80])"";
    if ($task.mm != 0 && $task.mm.exe_file != 0) { $exe = str($task.mm.exe_file.f_path.dentry.d_name.name, 80); }
`, name, filter)
	pathArg := `""`
	if fullPath {
		pathArg = `@path[tid]`
	}
	fmt.Fprintf(b, `    printf("write\t%%u\t%%llu\t%%u\t%%s\t%%s\t%%s\t%%s\t%%s\n", pid, (uint64)retval, $dev, comm, pcomm, $exe, $name, %s);
  }
`, pathArg)
	if fullPath {
		b.WriteString("  delete(@file, tid);\n  if (has_key(@path, tid)) { delete(@path, tid); }\n")
	}
	b.WriteString("}\n")
}
