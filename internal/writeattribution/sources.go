package writeattribution

import (
	"bufio"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	physicalSSD = regexp.MustCompile(`^(nvme[0-9]+n[0-9]+|sd[a-z]+)$`)
	containerID = regexp.MustCompile(`^(?:docker-|cri-containerd-|libpod-)?([0-9a-f]{12,64})(?:\.scope)?$`)
	privatePath = regexp.MustCompile(`(^|/)(1[3-9][0-9]{9})(/|$)`)
	mountEscape = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
)

type groupCounter struct {
	label      string
	bytes      uint64
	file       fs.FileInfo
	dockerID   string
	dockerName string
}

// The root always stays in the residual. A Docker scope includes its descendants.
// Elsewhere, using only leaves avoids counting inclusive parent counters twice.
func readGroups(root, deviceID string) (map[string]groupCounter, bool) {
	if _, err := os.Stat(filepath.Join(root, "cgroup.controllers")); err != nil {
		return nil, false
	}
	groups := make(map[string]groupCounter)
	readable := false
	_ = filepath.WalkDir(root, func(dir string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() || dir == root {
			return nil
		}
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return filepath.SkipDir
		}
		key := "/" + filepath.ToSlash(rel)
		label, docker := groupLabel(key)
		children, err := os.ReadDir(dir)
		if err != nil {
			return filepath.SkipDir
		}
		for _, child := range children {
			if child.IsDir() && !docker {
				return nil
			}
		}
		meta, err := entry.Info()
		if err == nil {
			f, err := os.Open(filepath.Join(dir, "io.stat"))
			if err == nil {
				bytes, ok := groupWriteBytes(f, deviceID)
				_ = f.Close()
				if ok {
					readable = true
					groups[key] = groupCounter{label: label, bytes: bytes, file: meta, dockerID: dockerCgroupID(key)}
				}
			}
		}
		return filepath.SkipDir
	})
	return groups, readable
}

func groupLabel(key string) (string, bool) {
	parts := strings.Split(strings.Trim(key, "/"), "/")
	for i, part := range parts {
		m := containerID.FindStringSubmatch(part)
		if len(m) != 0 && (strings.Contains(part, "-") ||
			(i > 0 && (parts[i-1] == "docker" || parts[i-1] == "containerd"))) {
			return "容器 " + m[1][:12], true
		}
	}
	return redactPath(path.Base(key)), false
}

func groupWriteBytes(r io.Reader, deviceID string) (uint64, bool) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 || fields[0] != deviceID {
			continue
		}
		for _, f := range fields[1:] {
			if value, ok := strings.CutPrefix(f, "wbytes="); ok {
				n, err := strconv.ParseUint(value, 10, 64)
				return n, err == nil
			}
		}
		return 0, false
	}
	// io.stat omits a device before the group first issues I/O on it.
	return 0, sc.Err() == nil
}

type mountEntry struct {
	id, deviceID, root, point, fsType, source string
}

func parseMounts(r io.Reader) map[string]mountEntry {
	out := make(map[string]mountEntry)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), 1024*1024)
	for sc.Scan() {
		left, right, ok := strings.Cut(sc.Text(), " - ")
		a, b := strings.Fields(left), strings.Fields(right)
		if ok && len(a) >= 6 && len(b) >= 3 {
			out[a[0]] = mountEntry{a[0], a[2], mountEscape.Replace(a[3]), mountEscape.Replace(a[4]), b[0], mountEscape.Replace(b[1])}
		}
	}
	if sc.Err() != nil {
		return nil
	}
	return out
}

func readMounts(pidDir string) map[string]mountEntry {
	f, err := os.Open(filepath.Join(pidDir, "mountinfo"))
	if err != nil {
		return nil
	}
	defer f.Close()
	return parseMounts(f)
}

func mountPath(m mountEntry, absolute string) (string, bool) {
	if m.point == "" || !within(m.point, absolute) {
		return "", false
	}
	return path.Join(m.root, strings.TrimPrefix(absolute, m.point)), true
}

func within(base, target string) bool {
	return target == base || strings.HasPrefix(target, strings.TrimRight(base, "/")+"/")
}

type pathHint struct {
	mount mountEntry
	path  string
}

func resolveHints(mounts map[string]mountEntry, dir string) []pathHint {
	var chosen mountEntry
	var hints []pathHint
	if dir != "" {
		for _, m := range mounts {
			if within(m.point, dir) && len(m.point) > len(chosen.point) {
				chosen = m
			} else if m.point != dir && within(dir, m.point) {
				hints = append(hints, pathHint{mount: m, path: m.root})
			}
		}
	}
	if inside, ok := mountPath(chosen, dir); ok {
		hints = append(hints, pathHint{mount: chosen, path: inside})
	}
	return hints
}

func (h pathHint) matches(m mountEntry, absolute string) bool {
	if h.path == "" || h.mount.deviceID != m.deviceID || h.mount.fsType != m.fsType || h.mount.source != m.source {
		return false
	}
	inside, ok := mountPath(m, absolute)
	return ok && within(h.path, inside)
}

type fileHint struct {
	Path     string `json:"path"`
	Verified bool   `json:"verified_mount"`
}

// inspectFiles accepts device proof from the descriptor's mount ID. An optional
// matching host volume supplies a hint, even for a bind mount inside a container.
func inspectFiles(pidDir string, ids map[string]bool, hints []pathHint) ([]fileHint, bool) {
	fdDir := filepath.Join(pidDir, "fd")
	entries, err := os.ReadDir(fdDir)
	if err != nil || len(entries) > 4096 {
		return nil, false
	}
	mounts := readMounts(pidDir)
	var files []fileHint
	seen := make(map[string]bool)
	allDirect, hasDirect := true, false
	for _, e := range entries {
		f, err := os.Open(filepath.Join(pidDir, "fdinfo", e.Name()))
		if err != nil {
			allDirect = false
			continue
		}
		id, writable, known := descriptor(f)
		_ = f.Close()
		if !known {
			allDirect = false
		}
		if !writable {
			continue
		}
		name, err := os.Readlink(filepath.Join(fdDir, e.Name()))
		if err != nil {
			allDirect = false
			continue
		}
		// Pipes, sockets and anonymous descriptors have no filesystem path.
		if !strings.HasPrefix(name, "/") {
			continue
		}
		m, ok := mounts[id]
		switch m.fsType {
		case "tmpfs", "devtmpfs", "devpts", "sysfs", "proc":
			continue
		}
		direct := ok && ids[m.deviceID] && m.fsType != "btrfs"
		allDirect = allDirect && direct
		hasDirect = hasDirect || direct
		if len(files) == 5 {
			continue
		}
		if !direct {
			matches := false
			for _, h := range hints {
				if h.matches(m, name) {
					matches = true
					break
				}
			}
			if !matches {
				continue
			}
		}
		name = redactPath(name)
		if !seen[name] {
			seen[name] = true
			files = append(files, fileHint{Path: name, Verified: direct})
		}
	}
	return files, allDirect && hasDirect
}

func descriptor(r io.Reader) (id string, writable, known bool) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		switch k {
		case "mnt_id":
			id = strings.TrimSpace(v)
		case "flags":
			flags, err := strconv.ParseUint(strings.TrimSpace(v), 8, 64)
			known = err == nil
			mode := flags & 3
			writable = known && (mode == 1 || mode == 2)
		}
	}
	return id, writable, known && sc.Err() == nil
}

type procCounter struct {
	start      string
	life       string
	bytes      uint64
	cancelled  uint64
	directLast bool
}

type candidate struct {
	pid, key, name, group string
	delta                 uint64
	files                 []fileHint
	estimated             uint64
}

func readProcesses(root string, previous map[string]procCounter, ids map[string]bool, hints []pathHint) (map[string]procCounter, []candidate, int) {
	current := make(map[string]procCounter)
	deltas := make([]candidate, 0)
	entries, err := os.ReadDir(root)
	if err != nil {
		return current, nil, 0
	}
	for _, e := range entries {
		if e.Name() == "" || !e.IsDir() {
			continue
		}
		if _, err := strconv.ParseUint(e.Name(), 10, 32); err != nil {
			continue
		}
		dir := filepath.Join(root, e.Name())
		start := startTime(readText(filepath.Join(dir, "stat")))
		bytes, cancelled, ok := processWriteBytes(readText(filepath.Join(dir, "io")))
		if start == "" || !ok {
			continue
		}
		old := previous[e.Name()]
		p := procCounter{start: start, bytes: bytes, cancelled: cancelled, life: old.life}
		current[e.Name()] = p
		if old.start != start || bytes <= old.bytes || cancelled < old.cancelled {
			continue
		}
		net, undo := bytes-old.bytes, cancelled-old.cancelled
		if net > undo {
			deltas = append(deltas, candidate{pid: e.Name(), delta: net - undo})
		}
	}
	sort.Slice(deltas, func(i, j int) bool {
		if deltas[i].delta != deltas[j].delta {
			return deltas[i].delta > deltas[j].delta
		}
		return deltas[i].pid < deltas[j].pid
	})
	if len(deltas) > detailLimit {
		deltas = deltas[:detailLimit]
	}
	for i := range deltas {
		d := &deltas[i]
		dir := filepath.Join(root, d.pid)
		p := current[d.pid]
		d.name = readText(filepath.Join(dir, "comm"))
		for _, line := range strings.Split(readText(filepath.Join(dir, "cgroup")), "\n") {
			if key, ok := strings.CutPrefix(line, "0::"); ok {
				p.life = key
				d.group, _ = groupLabel(key)
				break
			}
		}
		var direct bool
		d.files, direct = inspectFiles(dir, ids, hints)
		if d.name == "" || startTime(readText(filepath.Join(dir, "stat"))) != p.start {
			d.files = nil
			continue
		}
		old := previous[d.pid]
		if direct && old.directLast && p.life == old.life {
			d.estimated = d.delta
		}
		p.directLast = direct
		current[d.pid] = p
		d.key = d.name + "\x00" + p.life
	}
	return current, deltas, len(current)
}

func startTime(stat string) string {
	_, start := processIdentity(stat)
	return start
}

func processIdentity(stat string) (parent, start string) {
	i := strings.LastIndex(stat, ")")
	if i < 0 {
		return "", ""
	}
	fields := strings.Fields(stat[i+1:])
	if len(fields) <= 19 {
		return "", ""
	}
	return fields[1], fields[19]
}

func processWriteBytes(raw string) (written, cancelled uint64, ok bool) {
	for _, line := range strings.Split(raw, "\n") {
		name, s, _ := strings.Cut(line, ":")
		switch name {
		case "write_bytes":
			var err error
			written, err = strconv.ParseUint(strings.TrimSpace(s), 10, 64)
			ok = err == nil
		case "cancelled_write_bytes":
			var err error
			cancelled, err = strconv.ParseUint(strings.TrimSpace(s), 10, 64)
			if err != nil {
				return 0, 0, false
			}
		}
	}
	return
}

func readText(file string) string {
	b, _ := os.ReadFile(file)
	return strings.TrimSpace(string(b))
}

func redactPath(p string) string {
	return privatePath.ReplaceAllString(p, "${1}***${3}")
}
