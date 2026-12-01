// Package iotop 以严格只读方式读取宿主机 /proc：
// 1. 解析 /proc/1/mountinfo，把底层块分区名（如 mmcblk0p5、sda1）翻译为可读挂载点；
// 2. 差值采样 /proc/<pid>/io + comm + cmdline + cgroup，实时找出写入 Top 10 进程/容器；
// 3. 仅针对写入前 3 名活跃进程，扫描 /proc/<pid>/fd 与 fdinfo，提取正在以写模式打开的文件路径。
// 无需额外挂载宿主机根目录，完全兼容极空间 pid: host（开启 privileged 时可完整读取进程 I/O）。
package iotop

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WriterProc 描述一个活跃写入进程或容器。
type WriterProc struct {
	PID              int      `json:"pid"`
	Name             string   `json:"name"`
	Command          string   `json:"command,omitempty"`
	Container        string   `json:"container,omitempty"`       // 容器短 ID 或 systemd 服务名
	Category         string   `json:"category"`                  // "docker" | "system" | "app"
	WriteBytesPerSec float64  `json:"write_bytes_per_sec"`       // 实时物理落盘写入速率（B/s）
	TotalWriteBytes  uint64   `json:"total_write_bytes"`         // 进程启动至今累计落盘写入字节
	PeriodWriteBytes uint64   `json:"period_write_bytes,omitempty"` // 日/月/总周期榜单写入字节
	ActiveFiles      []string `json:"active_files,omitempty"`    // 仅对 Top 3 填充的当前活跃写入文件
}

// ProcDelta 描述单次采样周期内单个进程/容器身份产生的新增写入增量与开机累计值。
type ProcDelta struct {
	Key        string
	Name       string
	Container  string
	Category   string
	Command    string
	DeltaBytes uint64
	BootTotal  uint64
}

// Snapshot 是 /api/writers 返回的完整实时写入追踪快照。
type Snapshot struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Available   bool              `json:"available"`
	Period      string            `json:"period,omitempty"`       // "live" | "day" | "month" | "total"
	PeriodLabel string            `json:"period_label,omitempty"` // 周期中文标签
	TrackedDays int               `json:"tracked_days,omitempty"`
	Note        string            `json:"note,omitempty"`
	Mounts      map[string]string `json:"mounts,omitempty"` // dev base name -> readable mount point
	Writers     []WriterProc      `json:"writers"`
}

type procSample struct {
	writeBytes uint64
	at         time.Time
}

// Sampler 维护上一次各 PID 的 write_bytes 计数器，用于无阻塞差值计算速率与周期增量。
type Sampler struct {
	mu           sync.Mutex
	prev         map[int]procSample
	seeded       bool
	lastSampleAt time.Time
	last         Snapshot
}

// NewSampler 构造写入进程追踪采样器。
func NewSampler() *Sampler {
	return &Sampler{
		prev: make(map[int]procSample),
	}
}

// Last 返回最近一次快照。
func (s *Sampler) Last() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}

// Reset 清空上一次采样 PID 计数器缓存（在关闭进程追踪时调用，避免残留退出 PID 占内存）。
func (s *Sampler) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.prev) > 0 {
		s.prev = make(map[int]procSample)
	}
	s.seeded = false
	s.lastSampleAt = time.Time{}
}

func resolveProcRoot(procRoot string) string {
	if procRoot != "" {
		if _, err := os.Stat(filepath.Join(procRoot, "1")); err == nil {
			return procRoot
		}
	}
	return "/proc"
}

// ResolveMounts 读取 /proc/1/mountinfo（回退 /proc/self/mountinfo）建立 块设备名 -> 可读挂载点 映射。
func ResolveMounts(procRoot string) map[string]string {
	procRoot = resolveProcRoot(procRoot)
	candidates := []string{
		filepath.Join(procRoot, "1", "mountinfo"),
		filepath.Join(procRoot, "self", "mountinfo"),
	}
	for _, p := range candidates {
		if m := parseMountInfoFile(p); len(m) > 0 {
			return m
		}
	}
	return nil
}

// ResolveAllMounts 读取宿主机 mountinfo，返回每个块设备对应的全部挂载点（用于精准反查 /、/boot/efi、/zspace 等系统盘分区）。
func ResolveAllMounts(procRoot string) map[string][]string {
	procRoot = resolveProcRoot(procRoot)
	candidates := []string{
		filepath.Join(procRoot, "1", "mountinfo"),
		filepath.Join(procRoot, "self", "mountinfo"),
	}
	for _, p := range candidates {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		m := ParseMountInfoAll(f)
		f.Close()
		if len(m) > 0 {
			return m
		}
	}
	return nil
}

// ParseMountInfoAll 解析 Linux mountinfo 内容，保留每个块设备名对应的全部去重挂载点。
func ParseMountInfoAll(r interface{ Read([]byte) (int, error) }) map[string][]string {
	out := make(map[string][]string)
	seen := make(map[string]map[string]bool)

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 16*1024), 512*1024)
	for sc.Scan() {
		line := sc.Text()
		sepIdx := strings.Index(line, " - ")
		if sepIdx < 0 {
			continue
		}
		left := strings.Fields(line[:sepIdx])
		right := strings.Fields(line[sepIdx+3:])
		if len(left) < 5 || len(right) < 2 {
			continue
		}
		mountPoint := sanitizeMountLabel(unescapeMountPath(left[4]))
		source := right[1]
		if !strings.HasPrefix(source, "/dev/") {
			continue
		}
		devName := filepath.Base(source)
		if devName == "" || devName == "." || strings.HasPrefix(devName, "loop") {
			continue
		}
		if seen[devName] == nil {
			seen[devName] = make(map[string]bool)
		}
		if !seen[devName][mountPoint] {
			seen[devName][mountPoint] = true
			out[devName] = append(out[devName], mountPoint)
		}
	}
	return out
}

func parseMountInfoFile(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	return ParseMountInfo(f)
}

// ParseMountInfo 解析 Linux mountinfo 内容（导出方便单元测试）。
func ParseMountInfo(r interface{ Read([]byte) (int, error) }) map[string]string {
	out := make(map[string]string)
	scores := make(map[string]int)

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 16*1024), 512*1024)
	for sc.Scan() {
		line := sc.Text()
		sepIdx := strings.Index(line, " - ")
		if sepIdx < 0 {
			continue
		}
		left := strings.Fields(line[:sepIdx])
		right := strings.Fields(line[sepIdx+3:])
		if len(left) < 5 || len(right) < 2 {
			continue
		}
		mountPoint := unescapeMountPath(left[4])
		source := right[1]
		if !strings.HasPrefix(source, "/dev/") {
			continue
		}
		devName := filepath.Base(source)
		if devName == "" || devName == "." || strings.HasPrefix(devName, "loop") {
			continue
		}
		scVal := mountScore(mountPoint)
		if prev, ok := scores[devName]; !ok || scVal > prev {
			scores[devName] = scVal
			out[devName] = sanitizeMountLabel(mountPoint)
		}
	}
	return out
}

func unescapeMountPath(s string) string {
	s = strings.ReplaceAll(s, `\040`, " ")
	s = strings.ReplaceAll(s, `\011`, "\t")
	return s
}

func mountScore(mp string) int {
	switch {
	case mp == "/var/log" || strings.HasPrefix(mp, "/var/log/") || mp == "/zspace/applications/logs" || strings.HasPrefix(mp, "/zspace/applications/logs/"):
		return 100
	case mp == "/overlay" || strings.HasPrefix(mp, "/overlay"):
		return 95
	case mp == "/var/lib/docker" || strings.HasPrefix(mp, "/var/lib/docker"):
		return 90
	case mp == "/zspace":
		return 88
	case mp == "/boot/efi":
		return 86
	case mp == "/data" || mp == "/etc" || mp == "/var" || mp == "/boot":
		return 85
	case mp == "/":
		return 80
	case strings.HasPrefix(mp, "/tmp/zfsv3/") || strings.HasPrefix(mp, "/vol"):
		return 70
	case strings.HasPrefix(mp, "/proc") || strings.HasPrefix(mp, "/sys") || strings.HasPrefix(mp, "/dev"):
		return 10
	default:
		// 越短的常规挂载点优先级越高
		return 60 - minInt(len(mp), 45)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var phoneSegRe = regexp.MustCompile(`/(1[3-9][0-9]{9})(/|$)`)

// sanitizeMountLabel 避免挂载点里出现手机号账号段（如极空间 /tmp/zfsv3/nvme12/<phone>/...），直接隐去中间段。
func sanitizeMountLabel(mp string) string {
	return phoneSegRe.ReplaceAllString(mp, "/***${2}")
}

// Sample 执行一次完整进程写入采样（含 Top 3 活跃打开文件）并返回快照。
func (s *Sampler) Sample(procRoot string) Snapshot {
	snap, _ := s.SampleWithDeltas(procRoot, true)
	return snap
}

// SampleWithDeltas 执行进程写入采样，同时输出本周期各进程/容器的聚合增量（供日/月/总排行榜持久化）。
// inspectFiles=false 时跳过 /proc/<pid>/fd 扫描，用于无人查看页面时的极低开销后台增量统计。
func (s *Sampler) SampleWithDeltas(procRoot string, inspectFiles bool) (Snapshot, []ProcDelta) {
	procRoot = resolveProcRoot(procRoot)
	now := time.Now()
	mounts := ResolveMounts(procRoot)

	entries, err := os.ReadDir(procRoot)
	if err != nil {
		snap := Snapshot{
			GeneratedAt: now,
			Available:   false,
			Period:      "live",
			PeriodLabel: "实时写入速率",
			Note:        "无法读取宿主机 /proc 目录：" + err.Error(),
			Mounts:      mounts,
		}
		s.mu.Lock()
		s.last = snap
		s.mu.Unlock()
		return snap, nil
	}

	s.mu.Lock()
	prevMap := make(map[int]procSample, len(s.prev))
	for k, v := range s.prev {
		prevMap[k] = v
	}
	wasSeeded := s.seeded
	prevAt := s.lastSampleAt
	s.mu.Unlock()

	nextMap := make(map[int]procSample, len(prevMap))
	deltaAgg := make(map[string]*ProcDelta)
	var candidates []WriterProc
	var readableIO, deniedIO int

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		pidDir := filepath.Join(procRoot, e.Name())
		wBytes, err := readProcWriteBytes(filepath.Join(pidDir, "io"))
		if err != nil {
			if os.IsPermission(err) {
				deniedIO++
			}
			continue
		}
		readableIO++
		nextMap[pid] = procSample{writeBytes: wBytes, at: now}

		var bps float64
		var deltaBytes uint64
		if prev, ok := prevMap[pid]; ok {
			dt := now.Sub(prev.at).Seconds()
			if wBytes >= prev.writeBytes {
				deltaBytes = wBytes - prev.writeBytes
				if dt > 0.1 {
					bps = float64(deltaBytes) / dt
				}
			} else {
				// PID 被内核复用的新进程
				deltaBytes = wBytes
			}
		} else if wasSeeded && !prevAt.IsZero() && wBytes > 0 {
			// 仅当该进程确实是在上次采样之后新启动的，才计入本周期新增写入，避免把历史常驻进程开机总量算进「今日」
			if fi, statErr := os.Stat(pidDir); statErr == nil && fi.ModTime().After(prevAt) {
				deltaBytes = wBytes
			}
		}

		if bps < 1 && deltaBytes == 0 && wBytes < 64*1024 {
			continue
		}

		name := readTrimmed(filepath.Join(pidDir, "comm"))
		if name == "" {
			continue
		}
		cmd := readCmdline(filepath.Join(pidDir, "cmdline"), name)
		container, cat := detectContainerOrService(filepath.Join(pidDir, "cgroup"), name, cmd)

		key := name + "|" + container
		if agg, ok := deltaAgg[key]; ok {
			agg.DeltaBytes += deltaBytes
			agg.BootTotal += wBytes
		} else {
			deltaAgg[key] = &ProcDelta{
				Key:        key,
				Name:       name,
				Container:  container,
				Category:   cat,
				Command:    cmd,
				DeltaBytes: deltaBytes,
				BootTotal:  wBytes,
			}
		}

		candidates = append(candidates, WriterProc{
			PID:              pid,
			Name:             name,
			Command:          cmd,
			Container:        container,
			Category:         cat,
			WriteBytesPerSec: math.Round(bps*10) / 10,
			TotalWriteBytes:  wBytes,
		})
	}

	s.mu.Lock()
	s.prev = nextMap
	if readableIO > 0 {
		s.seeded = true
		s.lastSampleAt = now
	}
	s.mu.Unlock()

	if readableIO == 0 {
		note := "暂无可读的进程写入计数"
		if deniedIO > 0 {
			note = "需开启 privileged: true 与 pid: host 才能读取宿主机各进程的 /proc/<pid>/io 实时写入排行"
		}
		snap := Snapshot{
			GeneratedAt: now,
			Available:   false,
			Period:      "live",
			PeriodLabel: "实时写入速率",
			Note:        note,
			Mounts:      mounts,
		}
		s.mu.Lock()
		s.last = snap
		s.mu.Unlock()
		return snap, nil
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].WriteBytesPerSec != candidates[j].WriteBytesPerSec {
			return candidates[i].WriteBytesPerSec > candidates[j].WriteBytesPerSec
		}
		return candidates[i].TotalWriteBytes > candidates[j].TotalWriteBytes
	})
	if len(candidates) > 10 {
		candidates = candidates[:10]
	}

	// 仅为 Top 3 热点写入进程扫描正在以写模式打开的文件路径，保持极低开销
	if inspectFiles {
		for i := 0; i < len(candidates) && i < 3; i++ {
			candidates[i].ActiveFiles = inspectWritableFiles(filepath.Join(procRoot, strconv.Itoa(candidates[i].PID)), 5)
		}
	}

	snap := Snapshot{
		GeneratedAt: now,
		Available:   true,
		Period:      "live",
		PeriodLabel: "实时写入速率",
		Mounts:      mounts,
		Writers:     candidates,
	}
	if len(candidates) == 0 {
		snap.Note = "当前所有进程写入均处于极低空闲状态"
	}
	s.mu.Lock()
	s.last = snap
	s.mu.Unlock()

	deltas := make([]ProcDelta, 0, len(deltaAgg))
	for _, d := range deltaAgg {
		deltas = append(deltas, *d)
	}
	return snap, deltas
}

func readProcWriteBytes(path string) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	var writeBytes, cancelled uint64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "write_bytes:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "write_bytes:"))
			writeBytes, _ = strconv.ParseUint(v, 10, 64)
		} else if strings.HasPrefix(line, "cancelled_write_bytes:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "cancelled_write_bytes:"))
			cancelled, _ = strconv.ParseUint(v, 10, 64)
		}
	}
	if err := sc.Err(); err != nil {
		return 0, err
	}
	if writeBytes > cancelled {
		return writeBytes - cancelled, nil
	}
	return 0, nil
}

func readTrimmed(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readCmdline(path, fallback string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return fallback
	}
	parts := strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, sanitizeMountLabel(p))
		}
	}
	if len(cleaned) == 0 {
		return fallback
	}
	s := strings.Join(cleaned, " ")
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}

var (
	dockerHexRe  = regexp.MustCompile(`(?:docker[-/]|containerd[-/]|cri-containerd-)([0-9a-f]{12,64})`)
	systemdSvcRe = regexp.MustCompile(`([a-zA-Z0-9@_.-]+\.service)`)
)

func detectContainerOrService(cgroupPath, name, cmd string) (label, category string) {
	b, err := os.ReadFile(cgroupPath)
	if err == nil && len(b) > 0 {
		text := string(b)
		if m := dockerHexRe.FindStringSubmatch(text); len(m) >= 2 {
			return "容器 " + m[1][:12], "docker"
		}
		if strings.Contains(text, "docker") || strings.Contains(text, "containerd") || strings.Contains(text, "podman") {
			return "容器环境", "docker"
		}
		if m := systemdSvcRe.FindStringSubmatch(text); len(m) >= 2 {
			return strings.TrimSuffix(m[1], ".service"), "system"
		}
	}
	low := strings.ToLower(name + " " + cmd)
	if strings.Contains(low, "docker") || strings.Contains(low, "containerd") {
		return "Docker 引擎", "docker"
	}
	if strings.Contains(low, "journald") || strings.Contains(low, "rsyslog") || strings.Contains(low, "kworker") || strings.Contains(low, "jbd2") {
		return "系统服务", "system"
	}
	return "宿主机进程", "app"
}

// inspectWritableFiles 检查进程的 /proc/<pid>/fd 与 fdinfo，筛选出以写模式（O_WRONLY / O_RDWR）打开的真实文件路径。
func inspectWritableFiles(pidDir string, limit int) []string {
	fdDir := filepath.Join(pidDir, "fd")
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	out := make([]string, 0, limit)
	for _, e := range entries {
		if len(out) >= limit {
			break
		}
		fdName := e.Name()
		if !isFDWritable(filepath.Join(pidDir, "fdinfo", fdName)) {
			continue
		}
		target, err := os.Readlink(filepath.Join(fdDir, fdName))
		if err != nil || target == "" {
			continue
		}
		if !strings.HasPrefix(target, "/") {
			continue
		}
		if strings.HasPrefix(target, "/dev/") ||
			strings.HasPrefix(target, "/proc/") ||
			strings.HasPrefix(target, "/sys/") ||
			strings.HasPrefix(target, "/run/systemd/") ||
			strings.HasSuffix(target, ".pid") ||
			strings.HasSuffix(target, ".lock") ||
			strings.Contains(target, " (deleted)") {
			continue
		}
		clean := sanitizeMountLabel(target)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out
}

func isFDWritable(fdinfoPath string) bool {
	f, err := os.Open(fdinfoPath)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "flags:") {
			raw := strings.TrimSpace(strings.TrimPrefix(line, "flags:"))
			flags, err := strconv.ParseUint(raw, 8, 64)
			if err != nil {
				return false
			}
			// Linux open flags 最低两位：0=O_RDONLY, 1=O_WRONLY, 2=O_RDWR
			mode := flags & 0x3
			return mode == 1 || mode == 2
		}
	}
	return false
}

// DemoSnapshot 生成贴近真实 NAS 环境的演示写入排行、挂载点翻译与活跃写入文件路径。
func DemoSnapshot() Snapshot {
	now := time.Now()
	phase := float64(now.Unix()) / 8.0
	wave := func(base, amp, shift float64) float64 {
		v := base + amp*math.Sin(phase+shift)
		if v < 0 {
			return 0
		}
		return math.Round(v*10) / 10
	}

	return Snapshot{
		GeneratedAt: now,
		Available:   true,
		Mounts: map[string]string{
			"mmcblk0p1（演示数据）": "/boot",
			"mmcblk0p2（演示数据）": "/recovery",
			"mmcblk0p3（演示数据）": "/etc",
			"mmcblk0p4（演示数据）": "/overlay",
			"mmcblk0p5（演示数据）": "/var/log",
			"mmcblk0p6（演示数据）": "/data/cache",
			"mmcblk1p1（演示数据）": "/var/lib/docker",
			"mmcblk1p2（演示数据）": "/var/log",
			"mmcblk1p3（演示数据）": "/tmp/transcode",
		},
		Writers: []WriterProc{
			{
				PID:              1428,
				Name:             "dockerd",
				Command:          "/usr/bin/dockerd -H fd:// --data-root=/var/lib/docker",
				Container:        "Docker 引擎",
				Category:         "docker",
				WriteBytesPerSec: wave(13800, 4200, 0.2),
				TotalWriteBytes:  4_820_000_000,
				ActiveFiles: []string{
					"/var/lib/docker/containers/a4e91c.../a4e91c...-json.log",
					"/var/lib/docker/network/files/local-kv.db",
					"/var/lib/docker/overlay2/7b21e8.../diff/data/state.wal",
				},
			},
			{
				PID:              3192,
				Name:             "postgres",
				Command:          "postgres: walwriter (immich-db)",
				Container:        "容器 c8f2a910e3b1",
				Category:         "docker",
				WriteBytesPerSec: wave(9200, 3100, 1.3),
				TotalWriteBytes:  3_140_000_000,
				ActiveFiles: []string{
					"/var/lib/postgresql/data/pg_wal/0000000100000004000000A2",
					"/var/lib/postgresql/data/base/16384/2619",
				},
			},
			{
				PID:              412,
				Name:             "systemd-journald",
				Command:          "/lib/systemd/systemd-journald",
				Container:        "系统日志服务",
				Category:         "system",
				WriteBytesPerSec: wave(3400, 1400, 2.4),
				TotalWriteBytes:  1_290_000_000,
				ActiveFiles: []string{
					"/var/log/journal/9f3c20.../system.journal",
					"/var/log/journal/9f3c20.../user-1000.journal",
				},
			},
			{
				PID:              5084,
				Name:             "qbittorrent-nox",
				Command:          "/usr/bin/qbittorrent-nox --webui-port=8085",
				Container:        "容器 5e10b7d42c98",
				Category:         "docker",
				WriteBytesPerSec: wave(1850, 750, 3.1),
				TotalWriteBytes:  920_000_000,
			},
			{
				PID:              1980,
				Name:             "media-indexer",
				Command:          "/usr/libexec/nas/media-indexer --scan-delta",
				Container:        "系统服务",
				Category:         "system",
				WriteBytesPerSec: wave(740, 320, 4.0),
				TotalWriteBytes:  510_000_000,
			},
			{
				PID:              6210,
				Name:             "emmcguard",
				Command:          "/usr/local/bin/emmcguard -data /data",
				Container:        "容器 21d9f0a871bc",
				Category:         "docker",
				WriteBytesPerSec: wave(42, 18, 5.2),
				TotalWriteBytes:  18_400_000,
			},
		},
	}
}
