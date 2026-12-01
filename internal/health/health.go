// Package health 采集主机系统实时负载与非 eMMC 硬件健康度（CPU 细粒度占用/IOWait/Load/Uptime、
// 内存与缓存/Swap、网络吞吐、温度与风扇 hwmon、以及 SATA HDD / SATA SSD / NVMe SMART 与读写 I/O）。
// 设计原则：严格只读、任意单项失败均优雅降级并给出说明，不引发 panic 或阻塞请求。
package health

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"emmcguard/internal/diskstats"
)

type CPUInfo struct {
	UsagePercent  float64 `json:"usage_percent"`
	UserPercent   float64 `json:"user_percent"`
	SystemPercent float64 `json:"system_percent"`
	IOWaitPercent float64 `json:"iowait_percent"`
	Cores         int     `json:"cores,omitempty"`
	Load1         float64 `json:"load_1,omitempty"`
	Load5         float64 `json:"load_5,omitempty"`
	Load15        float64 `json:"load_15,omitempty"`
	RunningProcs  int     `json:"running_procs,omitempty"`
	TotalProcs    int     `json:"total_procs,omitempty"`
	Available     bool    `json:"available"`
	Note          string  `json:"note,omitempty"`
}

type MemInfo struct {
	TotalMB      int64   `json:"total_mb"`
	UsedMB       int64   `json:"used_mb"`
	AvailableMB  int64   `json:"available_mb,omitempty"`
	CachedMB     int64   `json:"cached_mb,omitempty"`
	SwapTotalMB  int64   `json:"swap_total_mb,omitempty"`
	SwapUsedMB   int64   `json:"swap_used_mb,omitempty"`
	UsagePercent float64 `json:"usage_percent"`
	Available    bool    `json:"available"`
	Note         string  `json:"note,omitempty"`
}

type NetInterface struct {
	Name  string  `json:"name"`
	RxBps float64 `json:"rx_bps"`
	TxBps float64 `json:"tx_bps"`
}

type NetworkInfo struct {
	RxBytesPerSec float64        `json:"rx_bytes_per_sec"`
	TxBytesPerSec float64        `json:"tx_bytes_per_sec"`
	Interfaces    []NetInterface `json:"interfaces,omitempty"`
	Available     bool           `json:"available"`
	Note          string         `json:"note,omitempty"`
}

type ThermalZone struct {
	Name   string  `json:"name"`
	TempC  float64 `json:"temp_c"`
	Source string  `json:"source,omitempty"`
}

type FanSensor struct {
	Name string `json:"name"`
	RPM  int64  `json:"rpm"`
}

type ThermalInfo struct {
	Zones     []ThermalZone `json:"zones"`
	Fans      []FanSensor   `json:"fans,omitempty"`
	Available bool          `json:"available"`
	Note      string        `json:"note,omitempty"`
}

type DiskSMART struct {
	Device                string   `json:"device"`
	Model                 string   `json:"model,omitempty"`
	Kind                  string   `json:"kind,omitempty"` // "NVMe SSD" | "SATA SSD" | "HDD" | "Disk"
	CapacityBytes         int64    `json:"capacity_bytes,omitempty"`
	RPM                   int      `json:"rpm,omitempty"`
	TempC                 float64  `json:"temp_c,omitempty"`
	PowerOnHours          int64    `json:"power_on_hours,omitempty"`
	SMARTPassed           *bool    `json:"smart_passed,omitempty"`
	HealthLevel           string   `json:"health_level"` // "ok" | "warn" | "crit" | "unknown"
	HealthHeadline        string   `json:"health_headline,omitempty"`
	ReallocatedSectorCt   int64    `json:"reallocated_sector_ct,omitempty"`
	PendingSectorCt       int64    `json:"pending_sector_ct,omitempty"`
	UncorrectableSectorCt int64    `json:"uncorrectable_sector_ct,omitempty"`
	UDMACRCErrorCt        int64    `json:"udma_crc_error_ct,omitempty"`
	StartStopCount        int64    `json:"start_stop_count,omitempty"`
	PowerCycleCount       int64    `json:"power_cycle_count,omitempty"`
	LoadCycleCount        int64    `json:"load_cycle_count,omitempty"`
	ReallocatedDelta7d    int64    `json:"reallocated_delta_7d,omitempty"`
	PendingDelta7d        int64    `json:"pending_delta_7d,omitempty"`
	UncorrectableDelta7d  int64    `json:"uncorrectable_delta_7d,omitempty"`
	CRCDelta7d            int64    `json:"crc_delta_7d,omitempty"`
	LoadCycleDelta7d      int64    `json:"load_cycle_delta_7d,omitempty"`
	BaselineDays          int      `json:"baseline_days,omitempty"`
	UsedPercent           *int     `json:"used_percent,omitempty"`
	AvailableSpare        *int     `json:"available_spare,omitempty"`
	MediaErrors           int64    `json:"media_errors,omitempty"`
	CriticalWarning       int64    `json:"critical_warning,omitempty"`
	UnsafeShutdowns       int64    `json:"unsafe_shutdowns,omitempty"`
	TotalWrittenBytes     int64    `json:"total_written_bytes,omitempty"`
	DailyWriteAvgBytes    float64  `json:"daily_write_avg_bytes,omitempty"`
	TrackedDays           int      `json:"tracked_days,omitempty"`
	EstRemainDays         *float64 `json:"est_remain_days,omitempty"`
	EstTotalTBW           *float64 `json:"est_total_tbw,omitempty"`
	LifespanSummary       string   `json:"lifespan_summary,omitempty"`
	LifespanConfidence    string   `json:"lifespan_confidence,omitempty"` // "high" | "medium" | "low" | "n/a"
	ReadBytesPerSec       float64  `json:"read_bytes_per_sec,omitempty"`
	WriteBytesPerSec      float64  `json:"write_bytes_per_sec,omitempty"`
	IOPS                  float64  `json:"iops,omitempty"`
	IsSystemDisk          bool     `json:"is_system_disk,omitempty"`
	IsBridgedEMMC         bool     `json:"is_bridged_emmc,omitempty"`
	SystemRole            string   `json:"system_role,omitempty"`
	Serial                string   `json:"-"`
	Available             bool     `json:"available"`
	Note                  string   `json:"note,omitempty"`
}

// ProbeOptions 控制物理盘 SMART 探测策略与告警阈值。
type ProbeOptions struct {
	RespectStandby bool
	TempWarnHDD    float64
	TempWarnNVMe   float64
}

// DefaultProbeOptions 返回默认探测选项。
func DefaultProbeOptions() ProbeOptions {
	return ProbeOptions{
		RespectStandby: true,
		TempWarnHDD:    52,
		TempWarnNVMe:   65,
	}
}

type SystemPoint struct {
	Time          time.Time `json:"t"`
	CPUPercent    float64   `json:"cpu_pct"`
	UserPercent   float64   `json:"user_pct"`
	SystemPercent float64   `json:"sys_pct"`
	IOWaitPercent float64   `json:"iowait_pct"`
	MemPercent    float64   `json:"mem_pct"`
	RxBps         float64   `json:"rx_bps"`
	TxBps         float64   `json:"tx_bps"`
	Load1         float64   `json:"load_1"`
}

type SystemInfo struct {
	GeneratedAt   time.Time     `json:"generated_at"`
	UptimeSeconds int64         `json:"uptime_seconds,omitempty"`
	CPU           CPUInfo       `json:"cpu"`
	Memory        MemInfo       `json:"memory"`
	Network       NetworkInfo   `json:"network"`
	Thermal       ThermalInfo   `json:"thermal"`
	Disks         []DiskSMART   `json:"disks"`
	Series        []SystemPoint `json:"series,omitempty"`
}

// Sampler 保存前一次 /proc 计数器用于无阻塞差值计算，同时缓存耗时较长的 SMART 扫描结果。
type Sampler struct {
	mu          sync.Mutex
	prevStat    cpuCounters
	hasPrevStat bool
	prevNet     map[string]netCounters
	prevNetTime time.Time
	prevDisk    map[string]diskstats.RawStat
	prevDiskAt  time.Time
	cachedSMART []DiskSMART
	lastSMARTAt time.Time
	SmartProbe  func(base DiskSMART, opts ProbeOptions) DiskSMART
}

func NewSampler() *Sampler {
	return &Sampler{
		prevNet:  make(map[string]netCounters),
		prevDisk: make(map[string]diskstats.RawStat),
	}
}

// Collect 保持无参数向后兼容的快速单次体检。
func Collect() SystemInfo {
	return CollectWithRoots("/sys", "/proc")
}

// CollectWithRoots 针对给定 sysRoot/procRoot 执行一次完整系统体检。
func CollectWithRoots(sysRoot, procRoot string) SystemInfo {
	return NewSampler().Sample(sysRoot, procRoot, true)
}

// Sample 执行一次采样；withSMART=true 时刷新物理盘 SMART，否则沿用上次缓存并刷新实时读写 I/O。
func (s *Sampler) Sample(sysRoot, procRoot string, withSMART bool) SystemInfo {
	return s.SampleWithOptions(sysRoot, procRoot, withSMART, DefaultProbeOptions())
}

// SampleWithOptions 支持自定义休眠避让与温度告警阈值的系统采样。
func (s *Sampler) SampleWithOptions(sysRoot, procRoot string, withSMART bool, opts ProbeOptions) SystemInfo {
	if opts.TempWarnHDD <= 0 {
		opts.TempWarnHDD = 52
	}
	if opts.TempWarnNVMe <= 0 {
		opts.TempWarnNVMe = 65
	}
	sysRoot = resolveSysRoot(sysRoot)
	procRoot = resolveProcRoot(procRoot)

	now := time.Now()
	cpuInfo := s.sampleCPU(procRoot)
	memInfo := collectMemory(procRoot)
	netInfo := s.sampleNetwork(procRoot, now)
	thermal := collectThermalAndFans(sysRoot)
	uptimeSec := readUptimeSeconds(procRoot)

	s.mu.Lock()
	needSMART := withSMART || s.lastSMARTAt.IsZero()
	cached := make([]DiskSMART, len(s.cachedSMART))
	copy(cached, s.cachedSMART)
	s.mu.Unlock()

	if needSMART {
		cached = collectSMARTWithProbe(sysRoot, opts, s.SmartProbe)
		s.mu.Lock()
		s.cachedSMART = cached
		s.lastSMARTAt = now
		s.mu.Unlock()
	}

	disks := s.attachDiskIO(procRoot, now, cached)
	return SystemInfo{
		GeneratedAt:   now,
		UptimeSeconds: uptimeSec,
		CPU:           cpuInfo,
		Memory:        memInfo,
		Network:       netInfo,
		Thermal:       thermal,
		Disks:         disks,
	}
}

func resolveProcRoot(procRoot string) string {
	if procRoot != "" {
		if _, err := os.Stat(filepath.Join(procRoot, "meminfo")); err == nil {
			return procRoot
		}
	}
	return "/proc"
}

func resolveSysRoot(sysRoot string) string {
	if sysRoot != "" {
		if _, err := os.Stat(filepath.Join(sysRoot, "class")); err == nil {
			return sysRoot
		}
		if _, err := os.Stat(filepath.Join(sysRoot, "block")); err == nil {
			return sysRoot
		}
	}
	return "/sys"
}

// ---------- CPU & Load Average & Uptime ----------

type cpuCounters struct {
	user, nice, system, idle, iowait, irq, softirq, steal uint64
	cores                                                 int
}

func (c cpuCounters) total() uint64 {
	return c.user + c.nice + c.system + c.idle + c.iowait + c.irq + c.softirq + c.steal
}

func (s *Sampler) sampleCPU(procRoot string) CPUInfo {
	cur, err := readProcStatCounters(procRoot)
	if err != nil {
		return CPUInfo{Available: false, Note: "无法读取 proc/stat：" + err.Error()}
	}

	s.mu.Lock()
	hasPrev := s.hasPrevStat
	prev := s.prevStat
	if !hasPrev {
		s.prevStat = cur
		s.hasPrevStat = true
	}
	s.mu.Unlock()

	if !hasPrev {
		time.Sleep(80 * time.Millisecond)
		cur2, err2 := readProcStatCounters(procRoot)
		if err2 == nil {
			s.mu.Lock()
			s.prevStat = cur2
			s.mu.Unlock()
			prev = cur
			cur = cur2
		}
	} else {
		s.mu.Lock()
		s.prevStat = cur
		s.mu.Unlock()
	}

	info := CPUInfo{Cores: cur.cores, Available: true}
	if l1, l5, l15, runP, totP, ok := readLoadAvg(procRoot); ok {
		info.Load1 = l1
		info.Load5 = l5
		info.Load15 = l15
		info.RunningProcs = runP
		info.TotalProcs = totP
	}

	tot1, tot2 := prev.total(), cur.total()
	if tot2 <= tot1 {
		return info
	}
	dTot := float64(tot2 - tot1)
	sub := func(a, b uint64) float64 {
		if a <= b {
			return 0
		}
		return float64(a - b)
	}
	dIdle := sub(cur.idle+cur.iowait, prev.idle+prev.iowait)
	dUser := sub(cur.user+cur.nice, prev.user+prev.nice)
	dSys := sub(cur.system+cur.irq+cur.softirq+cur.steal, prev.system+prev.irq+prev.softirq+prev.steal)
	dIOWait := sub(cur.iowait, prev.iowait)

	info.UsagePercent = clampPct((1 - dIdle/dTot) * 100)
	info.UserPercent = clampPct(dUser / dTot * 100)
	info.SystemPercent = clampPct(dSys / dTot * 100)
	info.IOWaitPercent = clampPct(dIOWait / dTot * 100)
	return info
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return roundTo(v, 1)
}

func readProcStatCounters(procRoot string) (cpuCounters, error) {
	f, err := os.Open(filepath.Join(procRoot, "stat"))
	if err != nil {
		return cpuCounters{}, err
	}
	defer f.Close()

	var c cpuCounters
	var found bool
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)[1:]
			vals := make([]uint64, 8)
			for i := 0; i < len(fields) && i < len(vals); i++ {
				v, err := strconv.ParseUint(fields[i], 10, 64)
				if err == nil {
					vals[i] = v
				}
			}
			c.user = vals[0]
			c.nice = vals[1]
			c.system = vals[2]
			c.idle = vals[3]
			c.iowait = vals[4]
			c.irq = vals[5]
			c.softirq = vals[6]
			c.steal = vals[7]
			found = true
			continue
		}
		if strings.HasPrefix(line, "cpu") && len(line) > 3 && line[3] >= '0' && line[3] <= '9' {
			c.cores++
		}
	}
	if !found {
		return cpuCounters{}, errors.New("未找到 cpu 汇总行")
	}
	return c, nil
}

func readLoadAvg(procRoot string) (l1, l5, l15 float64, runP, totP int, ok bool) {
	raw, err := os.ReadFile(filepath.Join(procRoot, "loadavg"))
	if err != nil {
		return 0, 0, 0, 0, 0, false
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 4 {
		return 0, 0, 0, 0, 0, false
	}
	v1, err1 := strconv.ParseFloat(fields[0], 64)
	v5, err2 := strconv.ParseFloat(fields[1], 64)
	v15, err3 := strconv.ParseFloat(fields[2], 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, 0, 0, false
	}
	parts := strings.SplitN(fields[3], "/", 2)
	if len(parts) == 2 {
		runP, _ = strconv.Atoi(parts[0])
		totP, _ = strconv.Atoi(parts[1])
	}
	return roundTo(v1, 2), roundTo(v5, 2), roundTo(v15, 2), runP, totP, true
}

func readUptimeSeconds(procRoot string) int64 {
	raw, err := os.ReadFile(filepath.Join(procRoot, "uptime"))
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || v < 0 {
		return 0
	}
	return int64(v)
}

// ---------- 内存与 Swap ----------

func collectMemory(procRoot string) MemInfo {
	f, err := os.Open(filepath.Join(procRoot, "meminfo"))
	if err != nil {
		return MemInfo{Available: false, Note: "无法读取 proc/meminfo：" + err.Error()}
	}
	defer f.Close()

	vals := map[string]int64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		numFields := strings.Fields(strings.TrimSpace(parts[1]))
		if len(numFields) == 0 {
			continue
		}
		if v, err := strconv.ParseInt(numFields[0], 10, 64); err == nil {
			vals[key] = v
		}
	}
	total, ok1 := vals["MemTotal"]
	avail, ok2 := vals["MemAvailable"]
	if !ok1 || !ok2 {
		return MemInfo{Available: false, Note: "meminfo 缺少 MemTotal/MemAvailable 字段"}
	}
	used := total - avail
	if used < 0 {
		used = 0
	}
	pct := 0.0
	if total > 0 {
		pct = float64(used) / float64(total) * 100
	}
	cached := vals["Buffers"] + vals["Cached"] + vals["SReclaimable"]
	swapTotal := vals["SwapTotal"]
	swapUsed := swapTotal - vals["SwapFree"]
	if swapUsed < 0 {
		swapUsed = 0
	}

	return MemInfo{
		TotalMB:      total / 1024,
		UsedMB:       used / 1024,
		AvailableMB:  avail / 1024,
		CachedMB:     cached / 1024,
		SwapTotalMB:  swapTotal / 1024,
		SwapUsedMB:   swapUsed / 1024,
		UsagePercent: roundTo(pct, 1),
		Available:    true,
	}
}

// ---------- 网络接口实时吞吐 ----------

type netCounters struct {
	rxBytes uint64
	txBytes uint64
}

func isVirtualOrLoopbackNIC(name string) bool {
	if name == "lo" {
		return true
	}
	for _, prefix := range []string{"veth", "vnet", "macvtap", "docker", "br-", "virbr", "tun", "tap", "tailscale", "wg", "zt", "cni", "flannel", "cali", "dummy"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func (s *Sampler) sampleNetwork(procRoot string, now time.Time) NetworkInfo {
	curMap, err := readProcNetDev(procRoot)
	if err != nil {
		return NetworkInfo{Available: false, Note: "无法读取 proc/net/dev：" + err.Error()}
	}

	s.mu.Lock()
	prevMap := s.prevNet
	prevAt := s.prevNetTime
	s.prevNet = curMap
	s.prevNetTime = now
	s.mu.Unlock()

	names := make([]string, 0, len(curMap))
	for name := range curMap {
		if !isVirtualOrLoopbackNIC(name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		// 若仅容器内单一 eth0 已被虚拟名匹配不到，回退保留非 lo 网卡。
		for name := range curMap {
			if name != "lo" {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return NetworkInfo{Available: false, Note: "未检测到活动网卡接口"}
	}

	dt := now.Sub(prevAt).Seconds()
	var totalRx, totalTx float64
	ifaces := make([]NetInterface, 0, len(names))
	for _, name := range names {
		cur := curMap[name]
		var rxBps, txBps float64
		if !prevAt.IsZero() && dt > 0.05 {
			if prev, ok := prevMap[name]; ok {
				if cur.rxBytes >= prev.rxBytes {
					rxBps = roundTo(float64(cur.rxBytes-prev.rxBytes)/dt, 1)
				}
				if cur.txBytes >= prev.txBytes {
					txBps = roundTo(float64(cur.txBytes-prev.txBytes)/dt, 1)
				}
			}
		}
		totalRx += rxBps
		totalTx += txBps
		ifaces = append(ifaces, NetInterface{Name: name, RxBps: rxBps, TxBps: txBps})
	}
	return NetworkInfo{
		RxBytesPerSec: roundTo(totalRx, 1),
		TxBytesPerSec: roundTo(totalTx, 1),
		Interfaces:    ifaces,
		Available:     true,
	}
}

func readProcNetDev(procRoot string) (map[string]netCounters, error) {
	// 优先读取 <procRoot>/1/net/dev：在挂载 /host/proc 或启用 pid: host 时可拿到宿主机真实物理网卡吞吐；
	// 不存在时平滑回退到 <procRoot>/net/dev。
	f, err := os.Open(filepath.Join(procRoot, "1/net/dev"))
	if err != nil {
		f, err = os.Open(filepath.Join(procRoot, "net/dev"))
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make(map[string]netCounters)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		iface := strings.TrimSpace(line[:colon])
		fields := strings.Fields(line[colon+1:])
		if len(fields) < 9 {
			continue
		}
		rx, err1 := strconv.ParseUint(fields[0], 10, 64)
		tx, err2 := strconv.ParseUint(fields[8], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		out[iface] = netCounters{rxBytes: rx, txBytes: tx}
	}
	return out, nil
}

// ---------- 温度（thermal_zone + hwmon）与风扇 ----------

func collectThermalAndFans(sysRoot string) ThermalInfo {
	var zones []ThermalZone
	var fans []FanSensor

	thermalBase := filepath.Join(sysRoot, "class/thermal")
	if entries, err := os.ReadDir(thermalBase); err == nil {
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), "thermal_zone") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(thermalBase, e.Name(), "temp"))
			if err != nil {
				continue
			}
			v, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
			if err != nil || v <= 0 || v > 140000 {
				continue
			}
			typeRaw, _ := os.ReadFile(filepath.Join(thermalBase, e.Name(), "type"))
			name := strings.TrimSpace(string(typeRaw))
			if name == "" {
				name = e.Name()
			}
			zones = append(zones, ThermalZone{Name: name, TempC: roundTo(v/1000, 1), Source: "thermal"})
		}
	}

	hwmonBase := filepath.Join(sysRoot, "class/hwmon")
	if hwmons, err := os.ReadDir(hwmonBase); err == nil {
		seenTempNames := make(map[string]bool)
		for _, z := range zones {
			seenTempNames[z.Name] = true
		}
		for _, h := range hwmons {
			dir := filepath.Join(hwmonBase, h.Name())
			chipRaw, _ := os.ReadFile(filepath.Join(dir, "name"))
			chip := strings.TrimSpace(string(chipRaw))
			if chip == "" {
				chip = h.Name()
			}
			files, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, f := range files {
				fn := f.Name()
				if strings.HasPrefix(fn, "temp") && strings.HasSuffix(fn, "_input") {
					prefix := strings.TrimSuffix(fn, "_input")
					raw, err := os.ReadFile(filepath.Join(dir, fn))
					if err != nil {
						continue
					}
					v, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
					if err != nil || v <= 0 || v > 140000 {
						continue
					}
					lblRaw, _ := os.ReadFile(filepath.Join(dir, prefix+"_label"))
					lbl := strings.TrimSpace(string(lblRaw))
					fullName := chip
					if lbl != "" {
						fullName = chip + " · " + lbl
					} else if prefix != "temp1" {
						fullName = chip + " · " + prefix
					}
					if seenTempNames[fullName] {
						continue
					}
					seenTempNames[fullName] = true
					zones = append(zones, ThermalZone{Name: fullName, TempC: roundTo(v/1000, 1), Source: "hwmon"})
				} else if strings.HasPrefix(fn, "fan") && strings.HasSuffix(fn, "_input") {
					prefix := strings.TrimSuffix(fn, "_input")
					raw, err := os.ReadFile(filepath.Join(dir, fn))
					if err != nil {
						continue
					}
					rpm, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
					if err != nil || rpm < 0 {
						continue
					}
					lblRaw, _ := os.ReadFile(filepath.Join(dir, prefix+"_label"))
					lbl := strings.TrimSpace(string(lblRaw))
					name := chip + " " + prefix
					if lbl != "" {
						name = chip + " · " + lbl
					}
					fans = append(fans, FanSensor{Name: name, RPM: rpm})
				}
			}
		}
	}

	// 若主板存在活跃风扇（RPM > 0），隐藏未接风扇的 0 RPM 空闲主板接口，避免干扰展示
	hasActiveFan := false
	for _, f := range fans {
		if f.RPM > 0 {
			hasActiveFan = true
			break
		}
	}
	if hasActiveFan {
		active := make([]FanSensor, 0, len(fans))
		for _, f := range fans {
			if f.RPM > 0 {
				active = append(active, f)
			}
		}
		fans = active
	} else if len(fans) > 1 {
		fans = fans[:1]
	}

	if len(zones) == 0 && len(fans) == 0 {
		return ThermalInfo{Available: false, Note: "未发现可读取的温度或风扇传感器"}
	}
	return ThermalInfo{Zones: zones, Fans: fans, Available: true}
}

// ---------- 物理磁盘探测、Sysfs 降级与 SMART 深度解析 ----------

type diskDesc struct {
	devPath       string
	name          string
	model         string
	kind          string
	capacityBytes int64
}

var nvmeWholeRe = regexp.MustCompile(`^nvme\d+n\d+$`)

func isPhysicalDiskName(name string) bool {
	if strings.HasPrefix(name, "nvme") {
		return nvmeWholeRe.MatchString(name)
	}
	if strings.HasPrefix(name, "sd") && len(name) >= 3 && len(name) <= 4 {
		for _, r := range name[2:] {
			if r < 'a' || r > 'z' {
				return false
			}
		}
		return true
	}
	return false
}

func discoverPhysicalDisks(sysRoot string) []diskDesc {
	byName := make(map[string]diskDesc)

	blockDir := filepath.Join(sysRoot, "block")
	if entries, err := os.ReadDir(blockDir); err == nil {
		for _, e := range entries {
			name := e.Name()
			if !isPhysicalDiskName(name) {
				continue
			}
			var capBytes int64
			if rawSize, err := os.ReadFile(filepath.Join(blockDir, name, "size")); err == nil {
				if sec, err := strconv.ParseInt(strings.TrimSpace(string(rawSize)), 10, 64); err == nil && sec > 0 {
					capBytes = sec * 512
				}
			}
			var model string
			if rawModel, err := os.ReadFile(filepath.Join(blockDir, name, "device/model")); err == nil {
				model = strings.TrimSpace(string(rawModel))
			}
			kind := "Disk"
			if strings.HasPrefix(name, "nvme") {
				kind = "NVMe SSD"
			} else if rawRot, err := os.ReadFile(filepath.Join(blockDir, name, "queue/rotational")); err == nil {
				switch strings.TrimSpace(string(rawRot)) {
				case "1":
					kind = "HDD"
				case "0":
					kind = "SATA SSD"
				}
			}
			byName[name] = diskDesc{
				devPath:       "/dev/" + name,
				name:          name,
				model:         model,
				kind:          kind,
				capacityBytes: capBytes,
			}
		}
	}

	if entries, err := os.ReadDir("/dev"); err == nil {
		for _, e := range entries {
			name := e.Name()
			if !isPhysicalDiskName(name) {
				continue
			}
			if _, exists := byName[name]; !exists {
				kind := "HDD"
				if strings.HasPrefix(name, "nvme") {
					kind = "NVMe SSD"
				}
				byName[name] = diskDesc{
					devPath: "/dev/" + name,
					name:    name,
					kind:    kind,
				}
			}
		}
	}

	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]diskDesc, 0, len(names))
	for _, n := range names {
		out = append(out, byName[n])
	}
	return out
}

func collectSMART(sysRoot string) []DiskSMART {
	return collectSMARTWithOptions(sysRoot, DefaultProbeOptions())
}

func collectSMARTWithOptions(sysRoot string, opts ProbeOptions) []DiskSMART {
	return collectSMARTWithProbe(sysRoot, opts, nil)
}

func collectSMARTWithProbe(sysRoot string, opts ProbeOptions, customProbe func(base DiskSMART, opts ProbeOptions) DiskSMART) []DiskSMART {
	descs := discoverPhysicalDisks(sysRoot)
	if len(descs) == 0 {
		return nil
	}
	var binPath string
	var binErr error
	if customProbe == nil {
		binPath, binErr = exec.LookPath("smartctl")
	}
	out := make([]DiskSMART, 0, len(descs))
	for _, desc := range descs {
		base := DiskSMART{
			Device:        desc.devPath,
			Model:         desc.model,
			Kind:          desc.kind,
			CapacityBytes: desc.capacityBytes,
			HealthLevel:   "unknown",
		}
		if customProbe != nil {
			out = append(out, customProbe(base, opts))
			continue
		}
		if binErr != nil {
			base.Available = false
			base.HealthHeadline = "仅基础信息（未检测到 smartctl）"
			base.Note = "容器未安装 smartmontools，仅显示 sysfs 容量与实时读写速率"
			out = append(out, base)
			continue
		}
		out = append(out, probeSMART(binPath, base, opts))
	}
	return out
}

func probeSMART(binPath string, base DiskSMART, opts ProbeOptions) DiskSMART {
	isNVMe := strings.HasPrefix(filepath.Base(base.Device), "nvme")
	// 机械/SATA 盘默认启用 -n standby 避免唤醒休眠盘体；NVMe 无旋转盘片直接探测。
	args := []string{"-a", "-j", base.Device}
	if opts.RespectStandby && !isNVMe {
		args = []string{"-n", "standby", "-a", "-j", base.Device}
	}
	parsed, ok := runSmartctlOnce(binPath, args, base, opts)
	if ok && parsed.Available {
		return parsed
	}
	// 部分 PCIe-NVMe 桥接芯片（如极空间 Z423 的 BayHub 桥接双 eMMC）在自动识别模式下可能读不到 NVMe 日志，
	// 显式指定 -d nvme 重试一次，确保桥接盘也能稳定拿全 SMART 指标。
	if isNVMe {
		if retry, rok := runSmartctlOnce(binPath, []string{"-d", "nvme", "-a", "-j", base.Device}, base, opts); rok && retry.Available {
			return retry
		}
	}
	return parsed
}

func runSmartctlOnce(binPath string, args []string, base DiskSMART, opts ProbeOptions) (DiskSMART, bool) {
	cmd := exec.Command(binPath, args...)
	outBytes, err := cmd.Output()
	if err != nil {
		// 检查是否为命令失败无 JSON（无权限），若输出内仍包含 JSON（smartctl 非零退出位如 bitmask），继续尝试解析。
		if len(outBytes) == 0 {
			base.Available = false
			base.HealthHeadline = "仅基础信息（SMART 未授权）"
			base.Note = "读取 SMART 失败（容器需开启 privileged 或挂载对应 /dev 节点 + CAP_SYS_RAWIO）：" + err.Error()
			return base, false
		}
	}

	parsed, perr := ParseSmartJSONWithOptions(base, outBytes, opts)
	if perr != nil {
		base.Available = false
		base.HealthHeadline = "解析 SMART 失败"
		base.Note = perr.Error()
		return base, false
	}
	return parsed, true
}

// ParseSmartJSON 从 smartctl -a -j 输出抽取 HDD / SATA SSD / NVMe 核心健康属性。
func ParseSmartJSON(base DiskSMART, rawJSON []byte) (DiskSMART, error) {
	return ParseSmartJSONWithOptions(base, rawJSON, DefaultProbeOptions())
}

// ParseSmartJSONWithOptions 允许指定温度告警阈值解析 smartctl -a -j。
func ParseSmartJSONWithOptions(base DiskSMART, rawJSON []byte, opts ProbeOptions) (DiskSMART, error) {
	var payload struct {
		ExitStatus int `json:"exit_status"`
		Smartctl   struct {
			ExitStatus int `json:"exit_status"`
			Messages   []struct {
				String string `json:"string"`
			} `json:"messages"`
		} `json:"smartctl"`
		ModelName    string `json:"model_name"`
		SerialNumber string `json:"serial_number"`
		RotationRate int    `json:"rotation_rate"`
		UserCapacity struct {
			Bytes int64 `json:"bytes"`
		} `json:"user_capacity"`
		SmartStatus *struct {
			Passed bool `json:"passed"`
		} `json:"smart_status"`
		Temperature struct {
			Current float64 `json:"current"`
		} `json:"temperature"`
		PowerOnTime struct {
			Hours int64 `json:"hours"`
		} `json:"power_on_time"`
		AtaSmartAttributes struct {
			Table []struct {
				ID    int    `json:"id"`
				Name  string `json:"name"`
				Value int    `json:"value"`
				Raw   struct {
					Value int64 `json:"value"`
				} `json:"raw"`
			} `json:"table"`
		} `json:"ata_smart_attributes"`
		NVMeLog *struct {
			CriticalWarning   int64   `json:"critical_warning"`
			Temperature       float64 `json:"temperature"`
			AvailableSpare    int     `json:"available_spare"`
			PercentageUsed    int     `json:"percentage_used"`
			DataUnitsWritten  int64   `json:"data_units_written"`
			PowerOnHours      int64   `json:"power_on_hours"`
			UnsafeShutdowns   int64   `json:"unsafe_shutdowns"`
			MediaErrors       int64   `json:"media_errors"`
		} `json:"nvme_smart_health_information_log"`
	}

	if err := json.Unmarshal(rawJSON, &payload); err != nil {
		return base, fmt.Errorf("解析 smartctl JSON 失败：%w", err)
	}

	// 若 smartctl 主动因 STANDBY 模式跳过探测，保留基础盘符说明即可。
	for _, m := range payload.Smartctl.Messages {
		low := strings.ToLower(m.String)
		if strings.Contains(low, "standby") {
			base.Available = false
			base.HealthLevel = "unknown"
			base.HealthHeadline = "硬盘休眠中（未唤醒）"
			base.Note = "检测到硬盘处于低功耗 STANDBY 休眠状态，已跳过 SMART 探测以避免频繁唤醒盘体"
			return base, nil
		}
		if strings.Contains(low, "permission denied") || strings.Contains(low, "operation not permitted") {
			base.Available = false
			base.HealthLevel = "unknown"
			base.HealthHeadline = "仅基础信息（SMART 未授权）"
			base.Note = m.String
			return base, nil
		}
	}

	// 若未拿到任何 SMART 健康结论、NVMe 日志或 ATA 属性表（常见于不支持 SAT 透传的 USB 硬盘盒），
	// 必须降级为不可用，避免误报绿色的“SMART 健康状态良好”。
	if payload.SmartStatus == nil && payload.NVMeLog == nil && len(payload.AtaSmartAttributes.Table) == 0 {
		base.Available = false
		base.HealthLevel = "unknown"
		base.HealthHeadline = "仅基础信息（设备不支持 SMART 透传）"
		if len(payload.Smartctl.Messages) > 0 {
			base.Note = payload.Smartctl.Messages[0].String
		} else {
			base.Note = "smartctl 未返回 SMART 健康属性，可能为 USB 桥接芯片不支持或虚拟磁盘"
		}
		return base, nil
	}

	d := base
	d.Available = true
	if payload.ModelName != "" {
		d.Model = payload.ModelName
	}
	if payload.SerialNumber != "" {
		d.Serial = strings.TrimSpace(payload.SerialNumber)
	}
	if payload.UserCapacity.Bytes > 0 {
		d.CapacityBytes = payload.UserCapacity.Bytes
	}
	if payload.RotationRate > 0 {
		d.RPM = payload.RotationRate
		d.Kind = "HDD"
	} else if d.Kind == "" || d.Kind == "Disk" {
		if payload.NVMeLog != nil || strings.Contains(base.Device, "nvme") {
			d.Kind = "NVMe SSD"
		} else if payload.SmartStatus != nil {
			d.Kind = "SATA SSD"
		}
	}

	if payload.SmartStatus != nil {
		p := payload.SmartStatus.Passed
		d.SMARTPassed = &p
	}
	d.TempC = payload.Temperature.Current
	d.PowerOnHours = payload.PowerOnTime.Hours

	if nl := payload.NVMeLog; nl != nil {
		d.Kind = "NVMe SSD"
		used := nl.PercentageUsed
		spare := nl.AvailableSpare
		d.UsedPercent = &used
		d.AvailableSpare = &spare
		d.MediaErrors = nl.MediaErrors
		d.CriticalWarning = nl.CriticalWarning
		d.UnsafeShutdowns = nl.UnsafeShutdowns
		if nl.Temperature > 0 && d.TempC <= 0 {
			d.TempC = nl.Temperature
		}
		if nl.PowerOnHours > 0 && d.PowerOnHours <= 0 {
			d.PowerOnHours = nl.PowerOnHours
		}
		if nl.DataUnitsWritten > 0 {
			// NVMe 规范：1 data unit = 1000 * 512 bytes = 512,000 bytes
			d.TotalWrittenBytes = nl.DataUnitsWritten * 512000
		}
	}

	var wearRemain *int
	for _, attr := range payload.AtaSmartAttributes.Table {
		switch {
		case attr.Name == "Start_Stop_Count" || attr.ID == 4:
			d.StartStopCount = attr.Raw.Value
		case attr.Name == "Reallocated_Sector_Ct" || attr.ID == 5:
			d.ReallocatedSectorCt = attr.Raw.Value
		case attr.Name == "Power_Cycle_Count" || attr.ID == 12:
			d.PowerCycleCount = attr.Raw.Value
		case attr.Name == "Load_Cycle_Count" || attr.ID == 193:
			d.LoadCycleCount = attr.Raw.Value
		case attr.Name == "Current_Pending_Sector" || attr.ID == 197:
			d.PendingSectorCt = attr.Raw.Value
		case attr.Name == "Offline_Uncorrectable" || attr.ID == 198:
			d.UncorrectableSectorCt = attr.Raw.Value
		case attr.Name == "UDMA_CRC_Error_Count" || attr.ID == 199:
			d.UDMACRCErrorCt = attr.Raw.Value
		case attr.Name == "Media_Wearout_Indicator" || attr.Name == "Wear_Leveling_Count" || attr.Name == "Percent_Lifetime_Remain" || attr.Name == "SSD_Life_Left" ||
			attr.ID == 177 || attr.ID == 202 || attr.ID == 231 || attr.ID == 233:
			if attr.Value >= 0 && attr.Value <= 100 && d.Kind != "HDD" {
				rem := attr.Value
				if attr.ID == 202 && attr.Raw.Value > 0 && attr.Raw.Value <= 100 && attr.Value == 100 {
					// 部分 Crucial/Micron SATA SSD 的 ID 202 raw 为已用百分比
					rem = 100 - int(attr.Raw.Value)
				}
				wearRemain = &rem
			}
		case attr.Name == "Power_On_Hours" || attr.ID == 9:
			if d.PowerOnHours == 0 && attr.Raw.Value > 0 && attr.Raw.Value < 1_000_000 {
				d.PowerOnHours = attr.Raw.Value
			}
		case attr.Name == "Temperature_Celsius" || attr.Name == "Airflow_Temperature_Cel" || attr.ID == 194 || attr.ID == 190:
			if d.TempC <= 0 {
				t := attr.Raw.Value & 0xFF
				if t >= 1 && t <= 120 {
					d.TempC = float64(t)
				}
			}
		case attr.Name == "Total_LBAs_Written" || attr.ID == 241 || strings.Contains(strings.ToLower(attr.Name), "host_writes") || strings.Contains(strings.ToLower(attr.Name), "total_writes"):
			if attr.Raw.Value > 0 && d.TotalWrittenBytes == 0 {
				lowName := strings.ToLower(attr.Name)
				switch {
				case strings.Contains(lowName, "32mib"):
					d.TotalWrittenBytes = attr.Raw.Value * 32 * 1024 * 1024
				case strings.Contains(lowName, "gib"):
					d.TotalWrittenBytes = attr.Raw.Value * 1024 * 1024 * 1024
				case strings.Contains(lowName, "mib"):
					d.TotalWrittenBytes = attr.Raw.Value * 1024 * 1024
				default:
					d.TotalWrittenBytes = attr.Raw.Value * 512
				}
			}
		}
	}
	if d.UsedPercent == nil && wearRemain != nil {
		used := 100 - *wearRemain
		if used < 0 {
			used = 0
		}
		d.UsedPercent = &used
	}

	EnrichDiskAssessment(&d, opts)
	return d, nil
}

// EnrichDiskAssessment 结合最新 SMART 指标、7 天增量和长期日均写入，统一计算健康评级与分介质寿命评估。
func EnrichDiskAssessment(d *DiskSMART, opts ProbeOptions) {
	if opts.TempWarnHDD <= 0 {
		opts.TempWarnHDD = 52
	}
	if opts.TempWarnNVMe <= 0 {
		opts.TempWarnNVMe = 65
	}
	d.HealthLevel, d.HealthHeadline = evaluateDiskHealth(*d, opts)
	computeDiskLifespan(d)
}

func computeDiskLifespan(d *DiskSMART) {
	if !d.Available {
		d.LifespanConfidence = "n/a"
		return
	}

	// 1. NVMe SSD / SATA SSD：支持剩余寿命时长预估（按实测磨损率与日均写入量交叉校准）
	if d.Kind == "NVMe SSD" || d.Kind == "SATA SSD" {
		if d.UsedPercent == nil {
			d.LifespanSummary = "未上报剩余寿命百分比，请关注温度与读写状态"
			d.LifespanConfidence = "low"
			return
		}
		used := *d.UsedPercent
		if used >= 100 {
			z := 0.0
			d.EstRemainDays = &z
			d.LifespanSummary = "已用寿命达 100% · 建议尽快备份更换"
			d.LifespanConfidence = "high"
			return
		}
		if used < 2 {
			d.LifespanSummary = "损耗极低（已用不足 2%）· 寿命余量充沛"
			d.LifespanConfidence = "low"
			return
		}

		remainPct := float64(100 - used)
		var estFromHistory, estFromDaily float64
		if d.PowerOnHours >= 24 {
			daysUsed := float64(d.PowerOnHours) / 24.0
			estFromHistory = daysUsed * (remainPct / float64(used))
		}
		if d.TotalWrittenBytes > 0 {
			impliedTotal := float64(d.TotalWrittenBytes) / (float64(used) / 100.0)
			tbw := roundTo(impliedTotal/1e12, 1)
			d.EstTotalTBW = &tbw
			remainBytes := impliedTotal - float64(d.TotalWrittenBytes)
			if remainBytes > 0 && d.DailyWriteAvgBytes > 1024 && d.TrackedDays >= 3 {
				estFromDaily = remainBytes / d.DailyWriteAvgBytes
			}
		}

		var chosen float64
		var basis string
		switch {
		case estFromDaily > 0 && estFromHistory > 0:
			// 近期长期日均与全周期历史损耗加权，既稳重又反映近期业务变化
			chosen = estFromDaily*0.6 + estFromHistory*0.4
			basis = "结合近期日均写入与历史损耗率"
		case estFromHistory > 0:
			chosen = estFromHistory
			basis = "按历史通电损耗速度推算"
		case estFromDaily > 0:
			chosen = estFromDaily
			basis = "按近期日均写入与推算 TBW"
		}

		if chosen > 0 {
			c := roundTo(chosen, 1)
			d.EstRemainDays = &c
			if used >= 5 || d.TrackedDays >= 7 {
				d.LifespanConfidence = "high"
			} else {
				d.LifespanConfidence = "medium"
			}
			d.LifespanSummary = fmt.Sprintf("%s：预计还可服役 %s", basis, formatDaysCN(chosen))
		} else {
			d.LifespanSummary = fmt.Sprintf("已用 %d%%，等待更多通电或写入记录以推算时长", used)
			d.LifespanConfidence = "low"
		}
		return
	}

	// 2. 机械硬盘（HDD）：不硬算“还剩几年”，改给服役龄段 + 磁头启停/坏道趋势评估
	d.EstRemainDays = nil
	d.LifespanConfidence = "n/a"
	ageStage := "服役龄未知"
	if d.PowerOnHours > 0 {
		years := float64(d.PowerOnHours) / (24.0 * 365.25)
		ageStr := formatHoursAsAge(d.PowerOnHours)
		switch {
		case years < 1:
			ageStage = "已服役 " + ageStr + " · 新盘期"
		case years < 3:
			ageStage = "已服役 " + ageStr + " · 黄金服役期"
		case years < 5:
			ageStage = "已服役 " + ageStr + " · 壮年期"
		default:
			ageStage = "已服役 " + ageStr + " · 高龄关注期，建议多副本备份"
		}
	}
	extra := ""
	if d.BaselineDays >= 3 && d.LoadCycleDelta7d > 0 {
		perDay := float64(d.LoadCycleDelta7d) / float64(d.BaselineDays)
		if perDay >= 100 {
			extra = fmt.Sprintf(" · 磁头日均加载 %.0f 次偏频，建议放宽休眠时间", perDay)
		}
	} else if d.LoadCycleCount >= 300000 {
		extra = fmt.Sprintf(" · 累计磁头加载 %d 次偏高", d.LoadCycleCount)
	}
	d.LifespanSummary = ageStage + extra
}

func formatDaysCN(days float64) string {
	if days <= 0 {
		return "0 天"
	}
	if days < 45 {
		return fmt.Sprintf("约 %.0f 天", days)
	}
	if days < 365 {
		return fmt.Sprintf("约 %.1f 个月", days/30.4375)
	}
	if days <= 36500 {
		return fmt.Sprintf("约 %.1f 年", days/365.25)
	}
	return "> 100 年"
}

func formatHoursAsAge(hours int64) string {
	if hours <= 0 {
		return "0 小时"
	}
	days := hours / 24
	if days < 30 {
		return fmt.Sprintf("%d 天", days)
	}
	years := days / 365
	months := (days % 365) / 30
	if years == 0 {
		return fmt.Sprintf("%d 个月", months)
	}
	if months == 0 {
		return fmt.Sprintf("%d 年", years)
	}
	return fmt.Sprintf("%d 年 %d 个月", years, months)
}

func evaluateDiskHealth(d DiskSMART, opts ProbeOptions) (level, headline string) {
	if !d.Available {
		return "unknown", d.HealthHeadline
	}
	if d.SMARTPassed != nil && !*d.SMARTPassed {
		return "crit", "SMART 自检未通过（FAILED）· 请立即备份换盘"
	}
	if d.CriticalWarning > 0 || d.MediaErrors > 0 {
		return "crit", fmt.Sprintf("NVMe 发现严重警告或媒体错误（错误 %d）", d.MediaErrors)
	}
	if d.UncorrectableSectorCt > 0 {
		if d.UncorrectableDelta7d > 0 {
			return "crit", fmt.Sprintf("近 7 天新增无法修复坏道（C6 = %d，+%d）· 立即备份", d.UncorrectableSectorCt, d.UncorrectableDelta7d)
		}
		return "crit", fmt.Sprintf("存在无法修复坏道（C6 = %d）· 高危", d.UncorrectableSectorCt)
	}
	newBad := d.ReallocatedDelta7d + d.PendingDelta7d
	if newBad >= 3 {
		return "crit", fmt.Sprintf("近 7 天坏扇区持续增长（+%d）· 强烈建议立即备份换盘", newBad)
	}
	if d.UsedPercent != nil && *d.UsedPercent >= 95 {
		return "crit", fmt.Sprintf("SSD 已用寿命达 %d%% · 接近耗尽", *d.UsedPercent)
	}
	if d.AvailableSpare != nil && *d.AvailableSpare <= 10 {
		return "crit", fmt.Sprintf("备用闪存块仅余 %d%% · 高危", *d.AvailableSpare)
	}
	tempWarn := opts.TempWarnHDD
	if tempWarn <= 0 {
		tempWarn = 52
	}
	tempCrit := tempWarn + 10
	if d.Kind == "NVMe SSD" {
		tempWarn = opts.TempWarnNVMe
		if tempWarn <= 0 {
			tempWarn = 65
		}
		tempCrit = tempWarn + 10
	}
	if d.TempC >= tempCrit {
		return "crit", fmt.Sprintf("硬盘温度过高（%.0f °C）· 检查散热风道", d.TempC)
	}
	if newBad > 0 {
		return "warn", fmt.Sprintf("近 7 天出现新增坏扇区（+%d）· 建议尽快备份观察", newBad)
	}
	if d.ReallocatedSectorCt > 0 || d.PendingSectorCt > 0 {
		return "warn", fmt.Sprintf("发现坏扇区记录（已替换 %d · 待检测 %d）", d.ReallocatedSectorCt, d.PendingSectorCt)
	}
	if d.UsedPercent != nil && *d.UsedPercent >= 80 {
		return "warn", fmt.Sprintf("SSD 已用寿命 %d%% · 建议开始留意备份", *d.UsedPercent)
	}
	if d.AvailableSpare != nil && *d.AvailableSpare <= 20 {
		return "warn", fmt.Sprintf("备用闪存块偏低（余 %d%%）", *d.AvailableSpare)
	}
	if d.TempC >= tempWarn {
		return "warn", fmt.Sprintf("硬盘温度偏高（%.0f °C）", d.TempC)
	}
	if d.CRCDelta7d > 0 {
		return "warn", fmt.Sprintf("近 7 天接口校验错误增加（C7 +%d）· 检查硬盘背板或线缆", d.CRCDelta7d)
	}
	return "ok", "SMART 健康状态良好"
}

func (s *Sampler) attachDiskIO(procRoot string, now time.Time, base []DiskSMART) []DiskSMART {
	if len(base) == 0 {
		return nil
	}
	curStats, err := diskstats.ReadRaw(procRoot)

	s.mu.Lock()
	prevStats := s.prevDisk
	prevAt := s.prevDiskAt
	if err == nil {
		s.prevDisk = curStats
		s.prevDiskAt = now
	}
	s.mu.Unlock()

	out := make([]DiskSMART, len(base))
	copy(out, base)
	if err != nil || prevAt.IsZero() {
		return out
	}
	dt := now.Sub(prevAt).Seconds()
	if dt <= 0.05 {
		return out
	}

	for i := range out {
		short := filepath.Base(out[i].Device)
		cur, ok1 := curStats[short]
		prev, ok2 := prevStats[short]
		if !ok1 || !ok2 {
			continue
		}
		var dReadSec, dWriteSec, dOps uint64
		if cur.SectorsRead >= prev.SectorsRead {
			dReadSec = cur.SectorsRead - prev.SectorsRead
		}
		if cur.SectorsWritten >= prev.SectorsWritten {
			dWriteSec = cur.SectorsWritten - prev.SectorsWritten
		}
		if cur.ReadsCompleted >= prev.ReadsCompleted {
			dOps += cur.ReadsCompleted - prev.ReadsCompleted
		}
		if cur.WritesCompleted >= prev.WritesCompleted {
			dOps += cur.WritesCompleted - prev.WritesCompleted
		}
		out[i].ReadBytesPerSec = roundTo(float64(dReadSec)*512/dt, 1)
		out[i].WriteBytesPerSec = roundTo(float64(dWriteSec)*512/dt, 1)
		out[i].IOPS = roundTo(float64(dOps)/dt, 1)
	}
	return out
}

func roundTo(v float64, decimals int) float64 {
	p := math.Pow10(decimals)
	return math.Round(v*p) / p
}

func boolPtr(b bool) *bool { return &b }
func intPtr(i int) *int    { return &i }

// DemoSystemInfo 返回虚构的系统体检与多盘健康基准快照，用于 -demo 模式。
func DemoSystemInfo() SystemInfo {
	return SystemInfo{
		GeneratedAt:   time.Now(),
		UptimeSeconds: 18*86400 + 6*3600 + 42*60,
		CPU: CPUInfo{
			UsagePercent:  23.4,
			UserPercent:   14.8,
			SystemPercent: 4.9,
			IOWaitPercent: 3.7,
			Cores:         4,
			Load1:         0.68,
			Load5:         0.54,
			Load15:        0.49,
			RunningProcs:  2,
			TotalProcs:    168,
			Available:     true,
		},
		Memory: MemInfo{
			TotalMB:      8192,
			UsedMB:       3640,
			AvailableMB:  4552,
			CachedMB:     2180,
			SwapTotalMB:  2048,
			SwapUsedMB:   112,
			UsagePercent: 44.4,
			Available:    true,
		},
		Network: NetworkInfo{
			RxBytesPerSec: 2840 * 1024,
			TxBytesPerSec: 8420 * 1024,
			Interfaces: []NetInterface{
				{Name: "eth0", RxBps: 2840 * 1024, TxBps: 8420 * 1024},
			},
			Available: true,
		},
		Thermal: ThermalInfo{
			Available: true,
			Zones: []ThermalZone{
				{Name: "cpu_thermal", TempC: 52.3, Source: "thermal"},
				{Name: "pch_soc", TempC: 44.0, Source: "hwmon"},
				{Name: "nvme0 · Composite", TempC: 46.5, Source: "hwmon"},
			},
			Fans: []FanSensor{
				{Name: "nct6775 · 系统风扇", RPM: 1420},
			},
		},
		Disks: []DiskSMART{
			func() DiskSMART {
				d := DiskSMART{
					Device:             "/dev/nvme0n1",
					Model:              "DEMO-NVME-512G",
					Kind:               "NVMe SSD",
					CapacityBytes:      512110190592,
					TempC:              46,
					PowerOnHours:       5420,
					SMARTPassed:        boolPtr(true),
					UsedPercent:        intPtr(18),
					AvailableSpare:     intPtr(100),
					TotalWrittenBytes:  28400 * 1000 * 1000 * 1000,
					DailyWriteAvgBytes: 36 * 1000 * 1000 * 1000,
					TrackedDays:        30,
					ReadBytesPerSec:    1240 * 1024,
					WriteBytesPerSec:   340 * 1024,
					IOPS:               64.5,
					Available:          true,
				}
				EnrichDiskAssessment(&d, DefaultProbeOptions())
				return d
			}(),
			func() DiskSMART {
				d := DiskSMART{
					Device:             "/dev/sda",
					Model:              "DEMO-IRONWOLF-4T",
					Kind:               "HDD",
					CapacityBytes:      4000787030016,
					RPM:                7200,
					TempC:              38,
					PowerOnHours:       8760,
					StartStopCount:     412,
					PowerCycleCount:    86,
					LoadCycleCount:     1840,
					LoadCycleDelta7d:   14,
					BaselineDays:       7,
					SMARTPassed:        boolPtr(true),
					TotalWrittenBytes:  14200 * 1000 * 1000 * 1000,
					DailyWriteAvgBytes: 42 * 1000 * 1000 * 1000,
					TrackedDays:        30,
					ReadBytesPerSec:    4820 * 1024,
					WriteBytesPerSec:   2150 * 1024,
					IOPS:               48.2,
					Available:          true,
				}
				EnrichDiskAssessment(&d, DefaultProbeOptions())
				return d
			}(),
			func() DiskSMART {
				d := DiskSMART{
					Device:              "/dev/sdb",
					Model:               "DEMO-REDPLUS-4T",
					Kind:                "HDD",
					CapacityBytes:       4000787030016,
					RPM:                 5400,
					TempC:               43,
					PowerOnHours:        31240,
					StartStopCount:      2180,
					PowerCycleCount:     214,
					LoadCycleCount:      48200,
					LoadCycleDelta7d:    920,
					ReallocatedSectorCt: 2,
					PendingSectorCt:     1,
					ReallocatedDelta7d:  1,
					BaselineDays:        7,
					SMARTPassed:         boolPtr(true),
					DailyWriteAvgBytes:  18 * 1000 * 1000 * 1000,
					TrackedDays:         30,
					ReadBytesPerSec:     920 * 1024,
					WriteBytesPerSec:    610 * 1024,
					IOPS:                14.8,
					Available:           true,
				}
				EnrichDiskAssessment(&d, DefaultProbeOptions())
				return d
			}(),
			{
				Device:             "/dev/sdc",
				Model:              "DEMO-ARCHIVE-8T",
				Kind:               "HDD",
				CapacityBytes:      8001563222016,
				HealthLevel:        "unknown",
				HealthHeadline:     "仅基础信息（SMART 未授权）",
				LifespanConfidence: "n/a",
				ReadBytesPerSec:    120 * 1024,
				WriteBytesPerSec:   45 * 1024,
				IOPS:               2.4,
				Available:          false,
				Note:               "演示场景：模拟无 privileged 权限时仍可读取容量与实时读写速率",
			},
		},
	}
}
