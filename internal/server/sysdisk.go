package server

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"emmcguard/internal/emmc"
	"emmcguard/internal/health"
)

var (
	partSuffixDigitDiskRe  = regexp.MustCompile(`^((?:nvme\d+n\d+|mmcblk\d+|loop\d+))p(\d+)$`)
	partSuffixLetterDiskRe = regexp.MustCompile(`^((?:sd|vd|hd|xvd)[a-z]{1,2})(\d+)$`)
)

// isPartitionOf 判断 partName 是否为整盘 diskName 的子分区（兼容 mmcblk0p1、nvme0n1p5、sda2）。
func isPartitionOf(partName, diskName string) bool {
	if partName == "" || diskName == "" || partName == diskName {
		return false
	}
	if m := partSuffixDigitDiskRe.FindStringSubmatch(partName); len(m) == 3 {
		return m[1] == diskName
	}
	if m := partSuffixLetterDiskRe.FindStringSubmatch(partName); len(m) == 3 {
		return m[1] == diskName
	}
	return false
}

// parentBlockDevice 将分区名还原为其所属整盘名（如 nvme0n1p3 -> nvme0n1，sda2 -> sda）。
func parentBlockDevice(devName string) string {
	devName = filepath.Base(strings.TrimSpace(devName))
	if m := partSuffixDigitDiskRe.FindStringSubmatch(devName); len(m) == 3 {
		return m[1]
	}
	if m := partSuffixLetterDiskRe.FindStringSubmatch(devName); len(m) == 3 {
		return m[1]
	}
	return devName
}

func isCoreSystemMount(mp string) bool {
	switch mp {
	case "/", "/boot", "/boot/efi", "/zspace", "/zspace/applications/logs", "/overlay":
		return true
	}
	return strings.HasPrefix(mp, "/zspace/applications/logs/")
}

// isBayHubBridgedEMMC 识别经 BayHub / O2Micro PCIe-to-eMMC 桥接暴露为 NVMe 的板载 eMMC 芯片（如极空间 Z423 的 BAYHUB Samsung-BJTD4R-0x0003-32GB）。
func isBayHubBridgedEMMC(d health.DiskSMART) bool {
	short := filepath.Base(strings.TrimSpace(d.Device))
	isNVMe := strings.HasPrefix(short, "nvme") || d.Kind == "NVMe SSD"
	if !isNVMe {
		return false
	}
	up := strings.ToUpper(strings.TrimSpace(d.Model))
	isBridge := strings.Contains(up, "BAYHUB") || strings.Contains(up, "O2MICRO") || strings.Contains(up, "BH72")
	if !isBridge {
		return false
	}
	// 板载 eMMC 常见容量为 8~128GB（含少量标称余量 <= 135GB），排除大容量用户 NVMe 数据盘。
	if d.CapacityBytes > 135*1e9 {
		return false
	}
	return true
}

func inferManufacturerFromModel(model string) string {
	up := strings.ToUpper(model)
	switch {
	case strings.Contains(up, "SAMSUNG"):
		return "Samsung"
	case strings.Contains(up, "FORESEE") || strings.Contains(up, "LONGSYS"):
		return "FORESEE"
	case strings.Contains(up, "KIOXIA") || strings.Contains(up, "TOSHIBA"):
		return "Kioxia"
	case strings.Contains(up, "MICRON") || strings.Contains(up, "CRUCIAL"):
		return "Micron"
	case strings.Contains(up, "HYNIX"):
		return "SK Hynix"
	case strings.Contains(up, "SANDISK") || strings.Contains(up, "WESTERN DIGITAL") || strings.Contains(up, "WDC"):
		return "Western Digital / SanDisk"
	case strings.Contains(up, "KINGSTON"):
		return "Kingston"
	case strings.Contains(up, "YMTC") || strings.Contains(up, "ZHITAI"):
		return "YMTC"
	case strings.Contains(up, "INTEL") || strings.Contains(up, "SOLIDIGM"):
		return "Intel"
	case strings.Contains(up, "PHISON"):
		return "Phison"
	case strings.Contains(up, "BAYHUB"):
		return "BayHub"
	default:
		return ""
	}
}

type sysDiskRole struct {
	IsSystemDisk  bool
	IsBridgedEMMC bool
	RoleLabel     string
}

func diskSMARTToSystemDevice(d health.DiskSMART, kind, role, transportNote string, sysMounts []string) emmc.Device {
	short := filepath.Base(strings.TrimSpace(d.Device))
	dev := emmc.Device{
		Name:              short,
		Path:              d.Device,
		Kind:              kind,
		Role:              role,
		TransportNote:     transportNote,
		Model:             strings.TrimSpace(d.Model),
		Serial:            d.Serial,
		ManufacturerName:  inferManufacturerFromModel(d.Model),
		SizeBytes:         d.CapacityBytes,
		LifeTimeTypA:      -1,
		LifeTimeTypB:      -1,
		PreEOLInfo:        -1,
		AvailableSpare:    d.AvailableSpare,
		TotalWrittenBytes: d.TotalWrittenBytes,
		PowerOnHours:      d.PowerOnHours,
		TempC:             d.TempC,
		CriticalWarning:   d.CriticalWarning,
		MediaErrors:       d.MediaErrors,
		UnsafeShutdowns:   d.UnsafeShutdowns,
		EstRemainDays:     d.EstRemainDays,
		EstTotalTBW:       d.EstTotalTBW,
		SMARTAvailable:    d.Available,
	}

	isBridged := kind == "emmc_nvme_bridge"
	kindCN := "系统盘"
	if isBridged {
		kindCN = "板载 eMMC（BayHub 桥接）"
	} else if kind == "nvme_sys" {
		kindCN = "NVMe 系统盘"
	} else if kind == "sata_sys" {
		kindCN = "SATA 系统盘"
	}

	if d.Available {
		if kind == "emmc_nvme_bridge" || kind == "nvme_sys" {
			dev.RawPreEOL = fmt.Sprintf("0x%02x", d.CriticalWarning)
		} else if d.SMARTPassed != nil {
			if *d.SMARTPassed {
				dev.RawPreEOL = "PASSED"
			} else {
				dev.RawPreEOL = "FAILED"
			}
		}

		usedPct := -1
		if d.UsedPercent != nil {
			usedPct = *d.UsedPercent
			dev.RawLifeTime = fmt.Sprintf("%d%%", usedPct)
		}

		lvl := d.HealthLevel
		if lvl != "ok" && lvl != "warn" && lvl != "crit" {
			lvl = "unknown"
		}
		lvlLabel := "暂无数据"
		switch lvl {
		case "ok":
			lvlLabel = "正常"
		case "warn":
			lvlLabel = "需要关注"
		case "crit":
			lvlLabel = "高危"
		}

		headline := d.HealthHeadline
		advice := "保持日常备份习惯即可，可结合下方日写入趋势与热点分区持续观察。"
		if lvl == "ok" && usedPct >= 0 {
			rem := 100 - usedPct
			if rem < 0 {
				rem = 0
			}
			spareTxt := ""
			if d.AvailableSpare != nil {
				spareTxt = fmt.Sprintf("，备用块 %d%%", *d.AvailableSpare)
			}
			headline = fmt.Sprintf("%s健康状态良好，已用寿命 %d%%（余 %d%%）%s。", kindCN, usedPct, rem, spareTxt)
		} else if lvl == "warn" {
			if usedPct >= 80 {
				headline = fmt.Sprintf("%s已用寿命达 %d%%（余 %d%%），建议留意后台写入负载。", kindCN, usedPct, maxIntLocal(0, 100-usedPct))
			}
			advice = "建议做好重要配置与数据备份，并通过下方写入排行排查是否存在持续高频刷写服务。"
		} else if lvl == "crit" {
			advice = "强烈建议立即备份系统配置与重要数据，排查异常写入进程，并联系厂商或尽快准备替换。"
		}

		src := "nvme_smart"
		if kind == "sata_sys" {
			src = "ata_smart"
		}
		dev.Health = emmc.Health{
			Level:       lvl,
			LevelLabel:  lvlLabel,
			UsedPercent: usedPct,
			Headline:    headline,
			Advice:      advice,
			Source:      src,
		}
	} else {
		dev.Health = emmc.Health{
			Level:       "unknown",
			LevelLabel:  "待授权读取",
			UsedPercent: -1,
			Headline:    fmt.Sprintf("已识别到 %s（%s），当前未获取到 SMART 寿命读数。", kindCN, short),
			Advice:      "请在 Compose 中启用 privileged: true 以读取已用寿命百分比与累计写入；实时写入曲线与日写入趋势仍可正常查看。",
			Source:      "sysfs",
		}
		if d.Note != "" {
			dev.Warnings = append(dev.Warnings, d.Note)
		}
	}

	if isBridged && role == "双系统备盘" && len(sysMounts) == 0 {
		dev.Warnings = append(dev.Warnings, "当前为未挂载的双系统备用 eMMC 分区（正常冗余待命状态），实时写入速率通常为 0 B/s。")
	}

	return dev
}

func maxIntLocal(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// classifyAndBuildSystemDevices 负责在无原生 /sys/block/mmcblk* 设备时，
// 优先识别 BayHub PCIe-NVMe 桥接板载 eMMC（如极空间 Z423 双 32GB eMMC），
// 其次自动识别挂载了 / 或 /boot 的通用 NVMe/SATA 系统盘，并同步返回各物理盘的系统盘徽章映射。
func classifyAndBuildSystemDevices(nativeEMMC []emmc.Device, sysDisks []health.DiskSMART, allMounts map[string][]string) ([]emmc.Device, map[string]sysDiskRole) {
	roles := make(map[string]sysDiskRole)

	// 汇总每块物理整盘挂载了哪些核心系统目录（如 /、/boot/efi、/zspace、/zspace/applications/logs）
	sysMountsByDisk := make(map[string][]string)
	hasRootByDisk := make(map[string]bool)
	for devName, mps := range allMounts {
		parent := parentBlockDevice(devName)
		for _, mp := range mps {
			if !isCoreSystemMount(mp) {
				continue
			}
			sysMountsByDisk[parent] = append(sysMountsByDisk[parent], mp)
			if mp == "/" {
				hasRootByDisk[parent] = true
			}
		}
	}

	// 无论是否存在原生 mmcblk*，先给物理盘中的 BayHub 桥接 eMMC 打上准确角色标识
	var bridgedDisks []health.DiskSMART
	for _, d := range sysDisks {
		short := filepath.Base(strings.TrimSpace(d.Device))
		if isBayHubBridgedEMMC(d) {
			bridgedDisks = append(bridgedDisks, d)
			roleLabel := "板载 eMMC 双系统备盘"
			if len(sysMountsByDisk[short]) > 0 {
				roleLabel = "板载 eMMC 主系统盘"
			}
			roles[short] = sysDiskRole{
				IsSystemDisk:  true,
				IsBridgedEMMC: true,
				RoleLabel:     roleLabel,
			}
		}
	}

	// 1. 存在原生 mmcblk*：100% 保持原行为不变
	if len(nativeEMMC) > 0 {
		return nativeEMMC, roles
	}

	// 2. 无原生 mmcblk*，但检测到 BayHub 桥接板载 eMMC（极空间 Z423 / 同类旗舰桥接方案）
	if len(bridgedDisks) > 0 {
		sort.SliceStable(bridgedDisks, func(i, j int) bool {
			si := filepath.Base(bridgedDisks[i].Device)
			sj := filepath.Base(bridgedDisks[j].Device)
			ri := hasRootByDisk[si]
			rj := hasRootByDisk[sj]
			if ri != rj {
				return ri
			}
			mi := len(sysMountsByDisk[si]) > 0
			mj := len(sysMountsByDisk[sj]) > 0
			if mi != mj {
				return mi
			}
			return si < sj
		})
		out := make([]emmc.Device, 0, len(bridgedDisks))
		for idx, d := range bridgedDisks {
			short := filepath.Base(d.Device)
			role := "双系统备盘"
			if len(sysMountsByDisk[short]) > 0 {
				role = "主系统盘"
			} else if len(bridgedDisks) == 1 {
				role = "主系统盘"
			} else if idx == 0 && len(sysMountsByDisk) == 0 {
				// 极端容器环境下若读不到宿主机 mountinfo，首盘按主系统盘标注
				role = "主系统盘"
			}
			if role == "主系统盘" {
				roles[short] = sysDiskRole{IsSystemDisk: true, IsBridgedEMMC: true, RoleLabel: "板载 eMMC 主系统盘"}
			}
			out = append(out, diskSMARTToSystemDevice(d, "emmc_nvme_bridge", role, "BayHub PCIe-NVMe 桥接 eMMC", sysMountsByDisk[short]))
		}
		return out, roles
	}

	// 3. 既无原生 eMMC 也无 BayHub 桥接：回退识别挂载了 /、/boot 等核心系统目录的通用 NVMe/SATA 系统盘（飞牛/群晖/Linux）
	var genericSys []health.DiskSMART
	for _, d := range sysDisks {
		short := filepath.Base(strings.TrimSpace(d.Device))
		if len(sysMountsByDisk[short]) == 0 {
			continue
		}
		genericSys = append(genericSys, d)
		roles[short] = sysDiskRole{
			IsSystemDisk:  true,
			IsBridgedEMMC: false,
			RoleLabel:     "系统盘",
		}
	}
	if len(genericSys) == 0 {
		return nil, roles
	}

	sort.SliceStable(genericSys, func(i, j int) bool {
		si := filepath.Base(genericSys[i].Device)
		sj := filepath.Base(genericSys[j].Device)
		if hasRootByDisk[si] != hasRootByDisk[sj] {
			return hasRootByDisk[si]
		}
		return si < sj
	})

	out := make([]emmc.Device, 0, len(genericSys))
	for _, d := range genericSys {
		short := filepath.Base(d.Device)
		kind := "sata_sys"
		note := d.Kind + " 系统盘"
		if strings.HasPrefix(short, "nvme") || d.Kind == "NVMe SSD" {
			kind = "nvme_sys"
			note = "NVMe SSD 系统盘"
		}
		out = append(out, diskSMARTToSystemDevice(d, kind, "系统盘", note, sysMountsByDisk[short]))
	}
	return out, roles
}
