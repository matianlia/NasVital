// Package emmc 扫描 Linux eMMC 设备的寿命健康信息（JEDEC EXT_CSD LIFE_TIME / PRE_EOL_INFO），
// 并把原始寄存器值翻译成普通用户能看懂的文字与风险等级。
//
// 参考标准：JEDEC JESD84-B51 EXT_CSD 字节 267（PRE_EOL_INFO）、268/269（DEVICE_LIFE_TIME_EST_TYP_A/B）。
// 内核通过 /sys/block/mmcblkN/device/life_time 和 /sys/block/mmcblkN/device/pre_eol_info 导出这两个字段。
package emmc

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Device 是一块被扫描到的系统盘（原生 eMMC、BayHub 等 PCIe-NVMe 桥接 eMMC，或无 eMMC 时的 NVMe/SATA 系统盘）及其健康信息。
type Device struct {
	Name string `json:"name"` // 如 mmcblk0 或 nvme0n1
	Path string `json:"path"` // /sys/block/mmcblk0 或 /dev/nvme0n1

	// Kind 区分系统盘形态：
	//   "emmc"             原生 Linux mmcblk* 板载 eMMC（JEDEC 寄存器）
	//   "emmc_nvme_bridge" 经 BayHub / O2Micro 等 PCIe-NVMe 桥接暴露为 NVMe 的板载 eMMC（如极空间 Z423）
	//   "nvme_sys"         通用 NVMe SSD 系统盘（如飞牛/群晖/Linux 装在 NVMe 上）
	//   "sata_sys"         通用 SATA SSD / HDD 系统盘
	Kind          string `json:"kind,omitempty"`
	Role          string `json:"role,omitempty"`           // 如 "主系统盘" / "双系统备盘" / "系统盘"
	TransportNote string `json:"transport_note,omitempty"` // 如 "BayHub PCIe-NVMe 桥接 eMMC"

	Model            string `json:"model,omitempty"`
	Serial           string `json:"serial,omitempty"`
	OEMID            string `json:"oemid,omitempty"`
	ManufacturerID   string `json:"manufacturer_id,omitempty"`
	ManufacturerName string `json:"manufacturer_name,omitempty"`
	ManufactureDate  string `json:"manufacture_date,omitempty"` // MM/YYYY
	SizeBytes        int64  `json:"size_bytes,omitempty"`

	// 原始寄存器文本，便于懂行的用户核对/截图反馈。
	RawLifeTime string `json:"raw_life_time,omitempty"`    // 如 "0x0b 0x0b"
	RawPreEOL   string `json:"raw_pre_eol_info,omitempty"` // 如 "0x01"

	// 解析出的数值（-1 表示缺失/不支持该字段）。
	LifeTimeTypA int `json:"life_time_typ_a"` // SLC 缓存区域磨损档位，0~10，11 表示超出预估
	LifeTimeTypB int `json:"life_time_typ_b"` // MLC 主存储区域磨损档位
	PreEOLInfo   int `json:"pre_eol_info"`    // 0 未定义 / 1 正常 / 2 警告 / 3 紧急

	// 桥接 eMMC（如 Z423 BayHub）或 NVMe/SATA 系统盘专属 SMART 精细健康指标。
	AvailableSpare    *int     `json:"available_spare,omitempty"`
	TotalWrittenBytes int64    `json:"total_written_bytes,omitempty"`
	PowerOnHours      int64    `json:"power_on_hours,omitempty"`
	TempC             float64  `json:"temp_c,omitempty"`
	CriticalWarning   int64    `json:"critical_warning,omitempty"`
	MediaErrors       int64    `json:"media_errors,omitempty"`
	UnsafeShutdowns   int64    `json:"unsafe_shutdowns,omitempty"`
	EstRemainDays     *float64 `json:"est_remain_days,omitempty"`
	EstTotalTBW       *float64 `json:"est_total_tbw,omitempty"`
	SMARTAvailable    bool     `json:"smart_available,omitempty"`

	// Interpret() 或系统盘桥接转换填充的解读结果。
	Health Health `json:"health"`

	Warnings []string `json:"warnings,omitempty"`
}

// Health 是面向普通用户的解读结果。
type Health struct {
	// Level: "unknown" | "ok" | "warn" | "crit"
	Level       string `json:"level"`
	LevelLabel  string `json:"level_label"`  // 正常 / 需要关注 / 高危
	UsedPercent int    `json:"used_percent"` // 估计已用寿命百分比下限，-1 表示无法估计
	Headline    string `json:"headline"`     // 一句话结论
	Advice      string `json:"advice"`       // 给小白的建议
	Source      string `json:"source"`       // 这个结论主要依据哪个字段
}

var mmcblkNameRe = regexp.MustCompile(`^mmcblk\d+$`)

// 常见 eMMC/NAND 厂商 ID（EXT_CSD MANFID，JEDEC 分配，节选，查不到时原样显示十六进制）。
var manfidNames = map[string]string{
	"0x00000002": "Kingston",
	"0x00000011": "Toshiba / Kioxia",
	"0x00000013": "Micron",
	"0x00000015": "Samsung",
	"0x00000037": "AMD/Spansion",
	"0x00000045": "Sandisk",
	"0x00000070": "Kingston",
	"0x00000090": "SK Hynix",
	"0x000000fe": "Micron",
	"0x00000089": "Intel",
	"0x00000094": "Sandisk",
	"0x0000009b": "YMTC",
}

// ScanDevices 遍历 sysRoot/block 下的 mmcblkN 设备（不含分区），读取其寿命寄存器。
// 默认优先读取 sysRoot（如 "/host/sys"），当宿主机不允许手动挂载 /sys（如极空间 Compose 校验）时自动回退到容器自带的 "/sys"。
func ScanDevices(sysRoot string) ([]Device, error) {
	if sysRoot == "" {
		sysRoot = "/sys"
	}
	blockDir := filepath.Join(sysRoot, "block")
	if sysRoot == "/host/sys" {
		if _, err := os.Stat(blockDir); err != nil {
			blockDir = "/sys/block"
		}
	}
	entries, err := os.ReadDir(blockDir)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败：%w", blockDir, err)
	}

	var devices []Device
	for _, e := range entries {
		name := e.Name()
		if !mmcblkNameRe.MatchString(name) {
			continue
		}
		devPath := filepath.Join(blockDir, name)
		devSysPath := filepath.Join(devPath, "device")
		if _, err := os.Stat(devSysPath); err != nil {
			// 没有 device/ 子目录的块设备不是我们关心的 eMMC 真实设备，跳过。
			continue
		}
		d := Device{Name: name, Path: devPath, Kind: "emmc", LifeTimeTypA: -1, LifeTimeTypB: -1, PreEOLInfo: -1}
		d.fillAttrs(devPath, devSysPath)
		d.Health = interpret(&d)
		devices = append(devices, d)
	}
	return devices, nil
}

func (d *Device) fillAttrs(devPath, devSysPath string) {
	d.Model = readTrim(filepath.Join(devSysPath, "name"))
	d.Serial = readTrim(filepath.Join(devSysPath, "serial"))
	d.OEMID = readTrim(filepath.Join(devSysPath, "oemid"))
	d.ManufactureDate = readTrim(filepath.Join(devSysPath, "date"))

	if manfid := readTrim(filepath.Join(devSysPath, "manfid")); manfid != "" {
		d.ManufacturerID = manfid
		key := strings.ToLower(manfid)
		if !strings.HasPrefix(key, "0x") {
			key = "0x" + key
		}
		if name, ok := manfidNames[key]; ok {
			d.ManufacturerName = name
		}
	}

	if sizeSectorsStr := readTrim(filepath.Join(devPath, "size")); sizeSectorsStr != "" {
		if sectors, err := strconv.ParseInt(sizeSectorsStr, 10, 64); err == nil {
			d.SizeBytes = sectors * 512
		}
	}

	if raw := readTrim(filepath.Join(devSysPath, "life_time")); raw != "" {
		d.RawLifeTime = raw
		fields := strings.Fields(raw)
		if len(fields) >= 1 {
			if v, ok := parseHexByte(fields[0]); ok {
				d.LifeTimeTypA = v
			} else {
				d.Warnings = append(d.Warnings, "life_time 字段 A 无法解析："+fields[0])
			}
		}
		if len(fields) >= 2 {
			if v, ok := parseHexByte(fields[1]); ok {
				d.LifeTimeTypB = v
			} else {
				d.Warnings = append(d.Warnings, "life_time 字段 B 无法解析："+fields[1])
			}
		}
	}

	if raw := readTrim(filepath.Join(devSysPath, "pre_eol_info")); raw != "" {
		d.RawPreEOL = raw
		if v, ok := parseHexByte(raw); ok {
			d.PreEOLInfo = v
		} else {
			d.Warnings = append(d.Warnings, "pre_eol_info 无法解析："+raw)
		}
	}

	if d.RawLifeTime == "" && d.RawPreEOL == "" {
		d.Warnings = append(d.Warnings, "这块设备没有暴露寿命寄存器（life_time/pre_eol_info），可能是读卡器/USB 转接导致内核拿不到 eMMC 扩展 CSD，或固件不支持。")
	}
}

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func parseHexByte(s string) (int, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")
	v, err := strconv.ParseInt(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return int(v), true
}

// interpret 把寄存器数值翻译成普通用户能看懂的结论。
//
// LIFE_TIME_EST_TYP_A/B 定义（JEDEC）：
//   0x00            尚无数据
//   0x01..0x0A      已用寿命 (n-1)*10% ~ n*10%（如 0x01 = 0~10%，0x0A = 90~100%）
//   0x0B 及以上      已超出厂商预估的最大寿命（社区俗称"寿命耗尽"，并非官方字面定义，但被广泛这样解读）
// PRE_EOL_INFO 定义：
//   0x00 未定义  0x01 正常(已用0~80%)  0x02 警告(已用80~90%，建议准备更换)  0x03 紧急(已用90~100%，随时可能出问题)
func interpret(d *Device) Health {
	h := Health{Level: "unknown", LevelLabel: "无数据", UsedPercent: -1, Source: "none"}

	// 优先用两个 life_time 字段里更差的那个，因为它们分别对应 SLC 缓存区和主存储区，
	// 任一区域耗尽都会导致整机不可写入。
	worstTyp := -1
	if d.LifeTimeTypA >= 0 {
		worstTyp = d.LifeTimeTypA
	}
	if d.LifeTimeTypB >= 0 && d.LifeTimeTypB > worstTyp {
		worstTyp = d.LifeTimeTypB
	}

	switch {
	case worstTyp >= 11:
		h.Level, h.LevelLabel, h.UsedPercent, h.Source = "crit", "高危：已超寿命上限", 100, "life_time"
		h.Headline = "这块芯片已经超过厂商预估的最大寿命（寄存器显示 0x0b 或更高），哪怕系统还在正常跑，随时可能出现写入失败、系统变砖。"
		h.Advice = "强烈建议立即完整备份系统盘上的配置/数据库，并联系厂商确认是否可更换系统盘或整机返厂；同时减少不必要的后台写入（日志级别调低、减少频繁同步任务）。"
	case worstTyp >= 9: // 0x09/0x0A -> 80%~100%
		h.Level, h.LevelLabel, h.UsedPercent, h.Source = "warn", "需要关注：寿命已用较多", (worstTyp-1)*10, "life_time"
		h.Headline = "系统盘已用寿命接近上限（约 " + fmt.Sprintf("%d%%~%d%%", (worstTyp-1)*10, worstTyp*10) + "），还能用，但不建议再加重日志、Docker 容器等高频写入的任务。"
		h.Advice = "建议做好数据备份，关注后续趋势是否快速上升；如果是刚买一两年就到这个档位，属于偏快磨损，可以联系客服咨询。"
	case worstTyp >= 1:
		h.Level, h.LevelLabel, h.UsedPercent, h.Source = "ok", "正常", (worstTyp-1)*10, "life_time"
		h.Headline = "系统盘寿命消耗正常（约已用 " + fmt.Sprintf("%d%%~%d%%", (worstTyp-1)*10, worstTyp*10) + "），继续正常使用即可。"
		h.Advice = "保持日常备份习惯即可，不需要特别处理。"
	case worstTyp == 0:
		h.Level, h.LevelLabel, h.Source = "unknown", "设备未上报", "life_time"
		h.Headline = "这块设备的寿命寄存器返回 0x00（尚无数据），暂时无法判断磨损程度。"
		h.Advice = "可以过几天再看看，部分设备需要运行一段时间后才会更新该数值。"
	}

	// 如果没有 life_time，退而用 pre_eol_info。
	if worstTyp < 0 && d.PreEOLInfo >= 0 {
		switch d.PreEOLInfo {
		case 1:
			h.Level, h.LevelLabel, h.UsedPercent, h.Source = "ok", "正常", 0, "pre_eol_info"
			h.Headline = "系统盘报告为正常状态（已用寿命 0~80% 区间）。"
			h.Advice = "继续正常使用，保持日常备份即可。"
		case 2:
			h.Level, h.LevelLabel, h.UsedPercent, h.Source = "warn", "需要关注", 80, "pre_eol_info"
			h.Headline = "系统盘报告已进入警告区间（已用寿命约 80%~90%），建议准备更换。"
			h.Advice = "建议做好备份，并开始考虑更换系统盘或整机的计划。"
		case 3:
			h.Level, h.LevelLabel, h.UsedPercent, h.Source = "crit", "高危", 90, "pre_eol_info"
			h.Headline = "系统盘报告为紧急状态（已用寿命 90%~100%），随时可能发生数据无法写入甚至丢失。"
			h.Advice = "强烈建议立即备份所有数据，并尽快更换系统盘或联系厂商处理。"
		default:
			h.Level, h.LevelLabel, h.Source = "unknown", "设备未上报", "pre_eol_info"
			h.Headline = "pre_eol_info 返回未定义值，暂时无法判断磨损程度。"
			h.Advice = "可以留意是否有其他异常（频繁掉线、Docker 容器反复重启等），作为辅助判断。"
		}
	}

	// 特别提醒：life_time 已耗尽但 pre_eol_info 仍显示正常——这是部分固件的已知差异，容易让用户误判"没事"。
	if worstTyp >= 11 && d.PreEOLInfo == 1 {
		d.Warnings = append(d.Warnings, "life_time 寄存器已显示超出预估寿命上限，但 pre_eol_info 仍报告“正常”——这两个字段由主控固件分别维护，并非所有厂商都会同步更新 pre_eol_info，请优先参考 life_time 的结论，不要因为 pre_eol_info 正常而掉以轻心。")
	}

	return h
}

// DemoDevices 返回虚构的设备数据，不读取任何真实硬件信息。
// 仅在显式开启演示模式（EMMCGUARD_DEMO=1）时使用，方便没有 eMMC 的机器（比如开发者的电脑）也能看到完整界面效果。
func DemoDevices() []Device {
	d1 := Device{
		Name: "mmcblk0（演示数据）", Kind: "emmc", Model: "DEMO-EMMC-32G", Serial: "DEMOSERIAL001",
		ManufacturerID: "0x11", ManufacturerName: "演示厂商", ManufactureDate: "01/2024",
		SizeBytes: 32 * 1e9, LifeTimeTypA: 3, LifeTimeTypB: 4, PreEOLInfo: 1,
		RawLifeTime: "0x03 0x04", RawPreEOL: "0x01",
	}
	d1.Health = interpret(&d1)

	d2 := Device{
		Name: "mmcblk1（演示数据）", Kind: "emmc", Model: "DEMO-EMMC-16G-OLD", Serial: "DEMOSERIAL002",
		ManufacturerID: "0x13", ManufacturerName: "演示厂商", ManufactureDate: "06/2022",
		SizeBytes: 16 * 1e9, LifeTimeTypA: 9, LifeTimeTypB: 11, PreEOLInfo: 2,
		RawLifeTime: "0x09 0x0b", RawPreEOL: "0x02",
	}
	d2.Health = interpret(&d2)
	d2.Warnings = append(d2.Warnings, "演示数据：模拟论坛反馈常见的 life_time 已超上限但 pre_eol_info 仍非紧急的不一致情况。")

	return []Device{d1, d2}
}
