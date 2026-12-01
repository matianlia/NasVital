package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"emmcguard/internal/emmc"
	"emmcguard/internal/health"
	"emmcguard/internal/iotop"
	"emmcguard/internal/store"
)

var (
	reportPhoneRe = regexp.MustCompile(`1[3-9][0-9]{9}`)
	reportIPv4Re  = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	reportZIDRe   = regexp.MustCompile(`\bZ[0-9]{8,}\b`)
)

func sanitizeText(s string) string {
	s = reportPhoneRe.ReplaceAllString(s, "***")
	s = reportIPv4Re.ReplaceAllString(s, "x.x.x.x")
	s = reportZIDRe.ReplaceAllString(s, "Z***")
	return s
}

func maskModelTail(model string) string {
	m := strings.TrimSpace(model)
	if len(m) <= 6 {
		return m
	}
	return m[:len(m)-4] + "****"
}

// SanitizedReport 是 /api/report 输出的脱敏体检报告结构，同时驱动 Markdown/JSON 导出与手机长图海报生成。
type SanitizedReport struct {
	GeneratedAt      time.Time            `json:"generated_at"`
	Version          string               `json:"version"`
	Demo             bool                 `json:"demo"`
	HostLabel        string               `json:"host_label"`
	SanitizedNotice string               `json:"sanitized_notice"`
	OverallLevel    string               `json:"overall_level"`
	OverallReason   string               `json:"overall_reason,omitempty"`
	EnduranceFactor int                  `json:"endurance_factor"`
	EMMC             []ReportEMMC         `json:"emmc"`
	DailyIO          store.DailyIOSummary `json:"daily_io"`
	TopWriters       []ReportWriter       `json:"top_writers"`
	System           ReportSystem         `json:"system"`
	Disks            []ReportDisk         `json:"disks"`
	Disclaimer       string               `json:"disclaimer"`
}

type ReportEMMC struct {
	Name              string   `json:"name"`
	Kind              string   `json:"kind,omitempty"`
	Role              string   `json:"role,omitempty"`
	TransportNote     string   `json:"transport_note,omitempty"`
	Model             string   `json:"model"`
	SizeBytes         int64    `json:"size_bytes"`
	Level             string   `json:"level"`
	Headline          string   `json:"headline"`
	UsedPercent       int      `json:"used_percent"`
	LifeTimeTypA      int      `json:"life_time_typ_a"`
	LifeTimeTypB      int      `json:"life_time_typ_b"`
	PreEOLInfo        int      `json:"pre_eol_info"`
	AvailableSpare    *int     `json:"available_spare,omitempty"`
	TotalWrittenBytes int64    `json:"total_written_bytes,omitempty"`
	PowerOnHours      int64    `json:"power_on_hours,omitempty"`
	TempC             float64  `json:"temp_c,omitempty"`
	CriticalWarning   int64    `json:"critical_warning,omitempty"`
	MediaErrors       int64    `json:"media_errors,omitempty"`
	EstRemainDays     *float64 `json:"est_remain_days,omitempty"`
	EstTotalTBW       *float64 `json:"est_total_tbw,omitempty"`
	SMARTAvailable    bool     `json:"smart_available,omitempty"`
	HotPartition      string   `json:"hot_partition,omitempty"`
	HotMountPoint     string   `json:"hot_mount_point,omitempty"`
}

type ReportWriter struct {
	Name             string   `json:"name"`
	Container        string   `json:"container,omitempty"`
	Category         string   `json:"category"`
	WriteBytesPerSec float64  `json:"write_bytes_per_sec"`
	TotalWriteBytes  uint64   `json:"total_write_bytes"`
	ActiveFiles      []string `json:"active_files,omitempty"`
}

type ReportSystem struct {
	UptimeSeconds int64                `json:"uptime_seconds"`
	CPU           health.CPUInfo       `json:"cpu"`
	Memory        health.MemInfo       `json:"memory"`
	RxBytesPerSec float64              `json:"rx_bytes_per_sec"`
	TxBytesPerSec float64              `json:"tx_bytes_per_sec"`
	MaxTempC      float64              `json:"max_temp_c"`
	Fans          []health.FanSensor   `json:"fans,omitempty"`
	Zones         []health.ThermalZone `json:"zones,omitempty"`
}

type ReportDisk struct {
	Device                string   `json:"device"`
	Model                 string   `json:"model"`
	Kind                  string   `json:"kind"`
	CapacityBytes         int64    `json:"capacity_bytes"`
	TempC                 float64  `json:"temp_c"`
	PowerOnHours          int64    `json:"power_on_hours"`
	HealthLevel           string   `json:"health_level"`
	HealthHeadline        string   `json:"health_headline"`
	UsedPercent           *int     `json:"used_percent,omitempty"`
	AvailableSpare        *int     `json:"available_spare,omitempty"`
	TotalWrittenBytes     int64    `json:"total_written_bytes,omitempty"`
	ReallocatedSectorCt   int64    `json:"reallocated_sector_ct"`
	PendingSectorCt       int64    `json:"pending_sector_ct"`
	UncorrectableSectorCt int64    `json:"uncorrectable_sector_ct"`
	ReallocatedDelta7d    int64    `json:"reallocated_delta_7d"`
	PendingDelta7d        int64    `json:"pending_delta_7d"`
	UncorrectableDelta7d  int64    `json:"uncorrectable_delta_7d"`
	StartStopCount        int64    `json:"start_stop_count"`
	LoadCycleCount        int64    `json:"load_cycle_count"`
	EstRemainDays         *float64 `json:"est_remain_days,omitempty"`
	EstTotalTBW           *float64 `json:"est_total_tbw,omitempty"`
	LifespanSummary       string   `json:"lifespan_summary,omitempty"`
	IsSystemDisk          bool     `json:"is_system_disk,omitempty"`
	IsBridgedEMMC         bool     `json:"is_bridged_emmc,omitempty"`
	SystemRole            string   `json:"system_role,omitempty"`
	Available             bool     `json:"available"`
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	st := store.DefaultSettings()
	if s.settings != nil {
		st = s.settings.Get()
	}
	maskHost := st.ReportMaskHostname
	maskModel := st.ReportMaskModelTail
	if q := r.URL.Query().Get("mask_host"); q == "true" || q == "1" {
		maskHost = true
	} else if q == "false" || q == "0" {
		maskHost = false
	}
	if q := r.URL.Query().Get("mask_model"); q == "true" || q == "1" {
		maskModel = true
	} else if q == "false" || q == "0" {
		maskModel = false
	}
	targetDev := r.URL.Query().Get("device")

	hostLabel := "NAS 设备（已隐藏主机名）"
	if s.cfg.Demo {
		hostLabel = "演示 NAS 主机"
	} else if !maskHost {
		if hn, err := os.Hostname(); err == nil && hn != "" {
			hostLabel = sanitizeText(hn)
		}
	}

	s.mu.RLock()
	emmcDevs := make([]emmc.Device, len(s.last))
	copy(emmcDevs, s.last)
	s.mu.RUnlock()

	var sys health.SystemInfo
	var writersSnap iotop.Snapshot
	if s.cfg.Demo {
		sys = demoSystemSnapshot()
		if st.EnableProcessIO {
			writersSnap = iotop.DemoSnapshot()
		}
	} else {
		s.sysMu.RLock()
		sys = s.sysLast
		s.sysMu.RUnlock()
		if st.EnableProcessIO {
			writersSnap = s.iotopSampler.Last()
			if writersSnap.GeneratedAt.IsZero() || time.Since(writersSnap.GeneratedAt) > 15*time.Second {
				writersSnap = s.sampleWritersAndRecord(true)
			}
		}
	}

	if targetDev == "" && len(emmcDevs) > 0 {
		targetDev = emmcDevs[0].Name
	}

	repEMMC := make([]ReportEMMC, 0, len(emmcDevs))
	emmcShortSet := make(map[string]bool, len(emmcDevs))
	primaryKind := "emmc"
	for _, d := range emmcDevs {
		emmcShortSet[d.Name] = true
		if d.Name == targetDev && d.Kind != "" {
			primaryKind = d.Kind
		}
		model := sanitizeText(d.Model)
		if maskModel && model != "" {
			model = maskModelTail(model)
		}
		repEMMC = append(repEMMC, ReportEMMC{
			Name:              sanitizeText(d.Name),
			Kind:              d.Kind,
			Role:              d.Role,
			TransportNote:     d.TransportNote,
			Model:             model,
			SizeBytes:         d.SizeBytes,
			Level:             d.Health.Level,
			Headline:          d.Health.Headline,
			UsedPercent:       d.Health.UsedPercent,
			LifeTimeTypA:      d.LifeTimeTypA,
			LifeTimeTypB:      d.LifeTimeTypB,
			PreEOLInfo:        d.PreEOLInfo,
			AvailableSpare:    d.AvailableSpare,
			TotalWrittenBytes: d.TotalWrittenBytes,
			PowerOnHours:      d.PowerOnHours,
			TempC:             d.TempC,
			CriticalWarning:   d.CriticalWarning,
			MediaErrors:       d.MediaErrors,
			EstRemainDays:     d.EstRemainDays,
			EstTotalTBW:       d.EstTotalTBW,
			SMARTAvailable:    d.SMARTAvailable,
		})
	}

	var dailySummary store.DailyIOSummary
	if targetDev != "" && s.dailyIO != nil {
		var devSize int64
		for _, d := range emmcDevs {
			if d.Name == targetDev {
				devSize = d.SizeBytes
				break
			}
		}
		dailySummary = s.dailyIO.Summary(targetDev, 30, s.hist, devSize)
	}

	// 取前 5 名写入进程并脱敏所有路径
	repWriters := make([]ReportWriter, 0, 5)
	for i, wt := range writersSnap.Writers {
		if i >= 5 {
			break
		}
		files := make([]string, 0, len(wt.ActiveFiles))
		for _, f := range wt.ActiveFiles {
			files = append(files, sanitizeText(f))
		}
		repWriters = append(repWriters, ReportWriter{
			Name:             sanitizeText(wt.Name),
			Container:        sanitizeText(wt.Container),
			Category:         wt.Category,
			WriteBytesPerSec: wt.WriteBytesPerSec,
			TotalWriteBytes:  wt.TotalWriteBytes,
			ActiveFiles:      files,
		})
	}

	var maxTemp float64
	for _, z := range sys.Thermal.Zones {
		if z.TempC > maxTemp {
			maxTemp = z.TempC
		}
	}

	repDisks := make([]ReportDisk, 0, len(sys.Disks))
	rank := map[string]int{"unknown": 0, "ok": 1, "warn": 2, "crit": 3}

	// 综合评级以当前选中的主 eMMC（若存在）+ 全部物理硬盘共同判定，避免选了正常盘却被另一块未选中的演示盘拉成“高危”。
	overall := "unknown"
	var emmcCrit, emmcWarn, diskCrit, diskWarn int
	for _, d := range emmcDevs {
		if targetDev != "" && d.Name != targetDev {
			continue
		}
		if rank[d.Health.Level] > rank[overall] {
			overall = d.Health.Level
		}
		if d.Health.Level == "crit" {
			emmcCrit++
		} else if d.Health.Level == "warn" {
			emmcWarn++
		}
	}

	for _, d := range sys.Disks {
		model := sanitizeText(d.Model)
		if maskModel && model != "" {
			model = maskModelTail(model)
		}
		short := filepath.Base(d.Device)
		if d.Available && !emmcShortSet[short] {
			if rank[d.HealthLevel] > rank[overall] {
				overall = d.HealthLevel
			}
			if d.HealthLevel == "crit" {
				diskCrit++
			} else if d.HealthLevel == "warn" {
				diskWarn++
			}
		}
		repDisks = append(repDisks, ReportDisk{
			Device:                sanitizeText(d.Device),
			Model:                 model,
			Kind:                  d.Kind,
			CapacityBytes:         d.CapacityBytes,
			TempC:                 d.TempC,
			PowerOnHours:          d.PowerOnHours,
			HealthLevel:           d.HealthLevel,
			HealthHeadline:        d.HealthHeadline,
			UsedPercent:           d.UsedPercent,
			AvailableSpare:        d.AvailableSpare,
			TotalWrittenBytes:     d.TotalWrittenBytes,
			ReallocatedSectorCt:   d.ReallocatedSectorCt,
			PendingSectorCt:       d.PendingSectorCt,
			UncorrectableSectorCt: d.UncorrectableSectorCt,
			ReallocatedDelta7d:    d.ReallocatedDelta7d,
			PendingDelta7d:        d.PendingDelta7d,
			UncorrectableDelta7d:  d.UncorrectableDelta7d,
			StartStopCount:        d.StartStopCount,
			LoadCycleCount:        d.LoadCycleCount,
			EstRemainDays:         d.EstRemainDays,
			EstTotalTBW:           d.EstTotalTBW,
			LifespanSummary:       d.LifespanSummary,
			IsSystemDisk:          d.IsSystemDisk,
			IsBridgedEMMC:         d.IsBridgedEMMC,
			SystemRole:            d.SystemRole,
			Available:             d.Available,
		})
	}

	sysLabel := "eMMC 系统盘"
	if primaryKind == "nvme_sys" || primaryKind == "sata_sys" {
		sysLabel = "系统盘"
	}
	overallReason := "全机核心指标正常"
	switch {
	case emmcCrit > 0 && diskCrit > 0:
		overallReason = "系统盘与物理盘存在高危项"
	case emmcCrit > 0:
		overallReason = sysLabel + "寿命超限或异常"
	case diskCrit > 0:
		overallReason = "物理硬盘存在高危项"
	case emmcWarn > 0 && diskWarn > 0:
		overallReason = "系统盘与物理盘存在关注项"
	case emmcWarn > 0:
		overallReason = sysLabel + "需要关注"
	case diskWarn > 0:
		overallReason = "物理硬盘存在预警项"
	case overall == "unknown":
		overallReason = "部分传感器待授权"
	}

	report := SanitizedReport{
		GeneratedAt:     time.Now(),
		Version:         s.cfg.Version,
		Demo:            s.cfg.Demo,
		HostLabel:       hostLabel,
		SanitizedNotice: "已自动脱敏：隐去内网 IP、个人账号/手机号路径与磁盘序列号",
		OverallLevel:    overall,
		OverallReason:   overallReason,
		EnduranceFactor: st.EnduranceFactor,
		EMMC:            repEMMC,
		DailyIO:         dailySummary,
		TopWriters:      repWriters,
		System: ReportSystem{
			UptimeSeconds: sys.UptimeSeconds,
			CPU:           sys.CPU,
			Memory:        sys.Memory,
			RxBytesPerSec: sys.Network.RxBytesPerSec,
			TxBytesPerSec: sys.Network.TxBytesPerSec,
			MaxTempC:      maxTemp,
			Fans:          sys.Thermal.Fans,
			Zones:         sys.Thermal.Zones,
		},
		Disks:      repDisks,
		Disclaimer: "本报告由 NasVital 只读采集生成，各项健康度与剩余时长预估仅供日常运维参考，不构成专业检测结论或厂商售后凭证。",
	}
	writeJSON(w, http.StatusOK, report)
}
