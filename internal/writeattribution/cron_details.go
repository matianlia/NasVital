package writeattribution

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type CronTaskDetail struct {
	Task      string              `json:"task"`
	Processes []CronProcessDetail `json:"processes"`
}

type CronProcessDetail struct {
	PID           string           `json:"pid"`
	ParentPID     string           `json:"parent_pid,omitempty"`
	Parent        string           `json:"parent,omitempty"`
	Executable    string           `json:"executable,omitempty"`
	TaskPath      string           `json:"task_path,omitempty"`
	Cgroup        string           `json:"cgroup,omitempty"`
	LastWriteAt   string           `json:"last_write_at,omitempty"`
	LastWrite     uint64           `json:"last_write_bytes"`
	WritableFiles []CronFileDetail `json:"writable_files"`
}

type CronFileDetail struct {
	Path        string `json:"path"`
	Kind        string `json:"kind,omitempty"`
	ModifiedAt  string `json:"modified_at"`
	Mount       string `json:"mount,omitempty"`
	Source      string `json:"source,omitempty"`
	Filesystem  string `json:"filesystem,omitempty"`
	SelectedSSD bool   `json:"selected_ssd"`
}

func (m *Monitor) CronTaskDetails(task string) (CronTaskDetail, bool) {
	out := CronTaskDetail{Task: task}
	if !safeName.MatchString(task) || task == "." || task == ".." {
		return out, false
	}
	type observedProcess struct {
		pid string
		cronIdentity
	}
	m.cronWrites.mu.Lock()
	var processes []observedProcess
	for pid, identity := range m.cronWrites.processes {
		if identity.name == task {
			processes = append(processes, observedProcess{pid, identity})
		}
	}
	m.cronWrites.mu.Unlock()
	sort.Slice(processes, func(i, j int) bool {
		a, b := processes[i], processes[j]
		if !a.lastWrite.Equal(b.lastWrite) {
			return a.lastWrite.After(b.lastWrite)
		}
		if a.writeBytes != b.writeBytes {
			return a.writeBytes > b.writeBytes
		}
		return a.pid < b.pid
	})
	proc, disk := attributionProcRoot(m.procRoot), m.diskDirectory()
	ids := physicalDiskIDs(disk, readText(filepath.Join(disk, "dev")))
	for _, entry := range processes[:min(len(processes), 8)] {
		if detail, ok := describeCronProcess(proc, entry.pid, entry.cronIdentity, ids); ok {
			out.Processes = append(out.Processes, detail)
		}
		if len(out.Processes) == 3 {
			break
		}
	}
	return out, true
}

func describeCronProcess(proc, pid string, identity cronIdentity, ids map[string]bool) (CronProcessDetail, bool) {
	dir := filepath.Join(proc, pid)
	parent, start := processIdentity(readText(filepath.Join(dir, "stat")))
	if start != identity.start {
		return CronProcessDetail{}, false
	}
	out := CronProcessDetail{PID: pid, ParentPID: parent, LastWrite: identity.writeBytes}
	if !identity.lastWrite.IsZero() {
		out.LastWriteAt = identity.lastWrite.In(time.Local).Format("01-02 15:04:05")
	}
	if name := readText(filepath.Join(proc, parent, "comm")); safeName.MatchString(name) {
		out.Parent = name
	}
	if exe, err := os.Readlink(filepath.Join(dir, "exe")); err == nil && path.IsAbs(exe) {
		out.Executable = redactPath(exe)
	}
	if file := cronTaskPath(readText(filepath.Join(dir, "cmdline")), identity.name); file != out.Executable {
		out.TaskPath = file
	}
	for _, line := range strings.Split(readText(filepath.Join(dir, "cgroup")), "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) == 3 {
			p := parts[2]
			for _, group := range strings.Split(p, "/") {
				if group == "cron.service" || group == "crond.service" {
					out.Cgroup = redactPath(p)
					break
				}
			}
		}
		if out.Cgroup != "" {
			break
		}
	}
	if out.Cgroup == "" {
		return CronProcessDetail{}, false
	}
	out.WritableFiles = describeCronFiles(dir, ids)
	return out, startTime(readText(filepath.Join(dir, "stat"))) == identity.start
}

func cronTaskPath(cmdline, name string) string {
	args := strings.Split(strings.TrimRight(cmdline, "\x00"), "\x00")
	if len(args) >= 3 && isCronShell(path.Base(args[0])) &&
		strings.HasPrefix(args[1], "-") && strings.HasSuffix(args[1], "c") {
		args = strings.Fields(args[2])
	}
	for _, arg := range args[:min(len(args), 8)] {
		arg = strings.Trim(arg, "'\"")
		if path.IsAbs(arg) && path.Base(arg) == name {
			return redactPath(arg)
		}
	}
	return ""
}

func describeCronFiles(dir string, ids map[string]bool) []CronFileDetail {
	fds := filepath.Join(dir, "fd")
	entries, err := os.ReadDir(fds)
	if err != nil {
		return nil
	}
	mounts := readMounts(dir)
	type timedFile struct {
		CronFileDetail
		modified time.Time
	}
	var files []timedFile
	seen := make(map[string]bool)
	for _, entry := range entries[:min(len(entries), 512)] {
		fd := filepath.Join(fds, entry.Name())
		target, err := os.Readlink(fd)
		if err != nil || !path.IsAbs(target) {
			continue
		}
		f, err := os.Open(filepath.Join(dir, "fdinfo", entry.Name()))
		if err != nil {
			continue
		}
		mountID, writable, known := descriptor(f)
		_ = f.Close()
		if !known || !writable {
			continue
		}
		info, err := os.Stat(fd)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		// The descriptor may have closed and been reused during sampling.
		if latest, err := os.Readlink(fd); err != nil || target != latest {
			continue
		}
		mount := mounts[mountID]
		shown := redactPath(target)
		key := shown + "\x00" + mountID
		if seen[key] {
			continue
		}
		seen[key] = true
		files = append(files, timedFile{
			CronFileDetail: CronFileDetail{
				Path: shown, Kind: cronFileKind(target),
				ModifiedAt: info.ModTime().In(time.Local).Format("01-02 15:04:05"),
				Mount:      redactPath(mount.point), Source: redactPath(mount.source), Filesystem: mount.fsType,
				SelectedSSD: ids[mount.deviceID] && mount.fsType != "btrfs",
			},
			modified: info.ModTime(),
		})
	}
	sort.Slice(files, func(i, j int) bool {
		if !files[i].modified.Equal(files[j].modified) {
			return files[i].modified.After(files[j].modified)
		}
		return files[i].Path < files[j].Path
	})
	result := make([]CronFileDetail, 0, min(len(files), 8))
	for _, file := range files[:min(len(files), 8)] {
		result = append(result, file.CronFileDetail)
	}
	return result
}

func cronFileKind(file string) string {
	lower := strings.ToLower(file)
	base := path.Base(lower)
	switch {
	case strings.Contains(lower, "/index/") || strings.Contains(base, "index"):
		return "索引线索"
	case strings.Contains(lower, "/logs/") || strings.HasSuffix(base, ".log"):
		return "日志线索"
	case strings.HasSuffix(base, ".db"), strings.Contains(base, ".sqlite"), strings.HasSuffix(base, "-wal"), strings.HasSuffix(base, "-shm"):
		return "数据库线索"
	case strings.Contains(lower, "/cache/"):
		return "缓存线索"
	}
	return ""
}
