package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"emmcguard/internal/emmc"
	"emmcguard/internal/health"
	webui "emmcguard/web"
)

func TestPartitionAndParentHelpers(t *testing.T) {
	cases := []struct {
		part string
		disk string
		want bool
	}{
		{"mmcblk0p1", "mmcblk0", true},
		{"mmcblk0p12", "mmcblk0", true},
		{"mmcblk0boot0", "mmcblk0", false},
		{"mmcblk0rpmb", "mmcblk0", false},
		{"nvme0n1p1", "nvme0n1", true},
		{"nvme0n1p5", "nvme0n1", true},
		{"nvme0n10", "nvme0n1", false},
		{"nvme0n2p1", "nvme0n1", false},
		{"sda1", "sda", true},
		{"sda12", "sda", true},
		{"sdaa", "sda", false},
		{"sdaa1", "sda", false},
		{"sdaa1", "sdaa", true},
		{"nvme0n1", "nvme0n1", false},
	}
	for _, tc := range cases {
		if got := isPartitionOf(tc.part, tc.disk); got != tc.want {
			t.Errorf("isPartitionOf(%q, %q) = %v, want %v", tc.part, tc.disk, got, tc.want)
		}
	}

	parentCases := map[string]string{
		"nvme0n1p3":      "nvme0n1",
		"/dev/nvme0n1p5": "nvme0n1",
		"mmcblk0p5":      "mmcblk0",
		"sda2":           "sda",
		"sdaa1":          "sdaa",
		"nvme0n1":        "nvme0n1",
	}
	for in, want := range parentCases {
		if got := parentBlockDevice(in); got != want {
			t.Errorf("parentBlockDevice(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestZ423BayHubDualEMMCFullFlow 按真实极空间 Z423 硬件拓扑（BayHub PCIe-NVMe 桥接双 32GB 三星 eMMC）
// 全链路验证 /api/health、/api/diskio、/api/system、/api/report、/api/history 及统计接口。
func TestZ423BayHubDualEMMCFullFlow(t *testing.T) {
	sysRoot := t.TempDir()
	procRoot := t.TempDir()
	dataDir := t.TempDir()

	// Z423 双 32GB 三星 eMMC（经 BayHub 桥接暴露为 nvme0n1 & nvme0n2）+ 1 块用户 1TB NVMe 数据盘
	writeTestFile(t, filepath.Join(sysRoot, "block/nvme0n1/size"), "61071360\n")
	writeTestFile(t, filepath.Join(sysRoot, "block/nvme0n1/device/model"), "BAYHUB Samsung-BJTD4R-0x0003-32GB\n")
	writeTestFile(t, filepath.Join(sysRoot, "block/nvme0n2/size"), "61071360\n")
	writeTestFile(t, filepath.Join(sysRoot, "block/nvme0n2/device/model"), "BAYHUB Samsung-BJTD4R-0x0003-32GB\n")
	writeTestFile(t, filepath.Join(sysRoot, "block/nvme2n1/size"), "1953525168\n")
	writeTestFile(t, filepath.Join(sysRoot, "block/nvme2n1/device/model"), "Samsung SSD 980 PRO 1TB\n")

	// 真实 Z423 挂载点：nvme0n1 挂载 /、/boot/efi、/zspace、/zspace/applications/logs；nvme0n2 为未挂载备盘
	mountInfo := strings.Join([]string{
		"26 1 259:3 / / rw,relatime - ext4 /dev/nvme0n1p3 rw",
		"27 26 259:2 / /boot/efi rw,relatime - vfat /dev/nvme0n1p2 rw",
		"28 26 259:4 / /zspace rw,relatime - ext4 /dev/nvme0n1p4 rw",
		"29 28 259:5 / /zspace/applications/logs rw,relatime - ext4 /dev/nvme0n1p5 rw",
		"30 26 259:11 / /tmp/zfsv3/nvme12/13800138000/data rw,relatime - ext4 /dev/nvme2n1p1 rw",
	}, "\n") + "\n"
	writeTestFile(t, filepath.Join(procRoot, "1/mountinfo"), mountInfo)
	writeTestFile(t, filepath.Join(procRoot, "meminfo"), "MemTotal: 16777216 kB\nMemAvailable: 8388608 kB\n")
	writeTestFile(t, filepath.Join(procRoot, "uptime"), "123456.0 234567.0\n")
	writeTestFile(t, filepath.Join(procRoot, "loadavg"), "0.35 0.30 0.27 1/180 1000\n")

	setDiskstats := func(mainSec, logSec uint64) {
		body := fmt.Sprintf(""+
			"259 0 nvme0n1 100 0 2048 10 500 0 %d 20 0 10 30\n"+
			"259 1 nvme0n1p1 10 0 64 1 0 0 0 0 0 0 0\n"+
			"259 2 nvme0n1p2 10 0 64 1 10 0 64 1 0 0 0\n"+
			"259 3 nvme0n1p3 40 0 512 2 100 0 2000 5 0 2 5\n"+
			"259 4 nvme0n1p4 20 0 512 2 150 0 4000 5 0 2 5\n"+
			"259 5 nvme0n1p5 20 0 512 2 240 0 %d 9 0 5 10\n"+
			"259 6 nvme0n2 10 0 64 1 0 0 0 0 0 0 0\n"+
			"259 7 nvme0n2p1 0 0 0 0 0 0 0 0 0 0 0\n"+
			"259 10 nvme2n1 500 0 8192 20 900 0 50000 30 0 10 30\n",
			mainSec, logSec,
		)
		writeTestFile(t, filepath.Join(procRoot, "diskstats"), body)
	}
	setDiskstats(200000, 100000)

	s, err := New(Config{
		Listen:       ":0",
		SysRoot:      sysRoot,
		ProcRoot:     procRoot,
		DataDir:      dataDir,
		ScanInterval: time.Minute,
		Retain:       30 * 24 * time.Hour,
		MinGap:       time.Hour,
		WebFS:        webui.Files,
		Version:      "0.3.2-test",
		Demo:         false,
	})
	if err != nil {
		t.Fatalf("new z423 server: %v", err)
	}
	defer s.Close()

	// 注入与真实 Z423 smartctl -a -d nvme /dev/nvme0n1 一致的 JSON 响应
	z423SmartJSON := []byte(`{
		"model_name": "BAYHUB Samsung-BJTD4R-0x0003-32GB",
		"serial_number": "TESTBAYHUBSERIAL0001",
		"user_capacity": { "bytes": 31268536320 },
		"smart_status": { "passed": true },
		"temperature": { "current": 35 },
		"power_on_time": { "hours": 16752 },
		"nvme_smart_health_information_log": {
			"critical_warning": 0,
			"temperature": 35,
			"available_spare": 100,
			"percentage_used": 5,
			"data_units_written": 37168002,
			"power_on_hours": 16752,
			"unsafe_shutdowns": 0,
			"media_errors": 0
		}
	}`)
	userNVMeJSON := []byte(`{
		"model_name": "Samsung SSD 980 PRO 1TB",
		"user_capacity": { "bytes": 1000204886016 },
		"smart_status": { "passed": true },
		"nvme_smart_health_information_log": {
			"critical_warning": 0,
			"temperature": 42,
			"available_spare": 100,
			"percentage_used": 3,
			"data_units_written": 12000000,
			"power_on_hours": 5000,
			"media_errors": 0
		}
	}`)
	s.sysSampler.SmartProbe = func(base health.DiskSMART, opts health.ProbeOptions) health.DiskSMART {
		if strings.HasSuffix(base.Device, "nvme0n1") || strings.HasSuffix(base.Device, "nvme0n2") {
			parsed, err := health.ParseSmartJSONWithOptions(base, z423SmartJSON, opts)
			if err != nil {
				t.Fatalf("parse z423 smart: %v", err)
			}
			return parsed
		}
		parsed, err := health.ParseSmartJSONWithOptions(base, userNVMeJSON, opts)
		if err != nil {
			t.Fatalf("parse user nvme smart: %v", err)
		}
		return parsed
	}

	// 执行带 SMART 的系统采样（应自动联动同步顶部驾驶舱 BayHub 设备）
	s.sampleSystem(true)

	// 1. 验证 /api/health 返回双 BayHub eMMC，主盘 nvme0n1 排第一，备盘 nvme0n2 排第二
	hRec := httptest.NewRecorder()
	s.handleHealth(hRec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	var hResp healthResponse
	if err := json.Unmarshal(hRec.Body.Bytes(), &hResp); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if len(hResp.Devices) != 2 {
		t.Fatalf("expected 2 BayHub bridged eMMC devices, got %d: %+v", len(hResp.Devices), hResp.Devices)
	}
	d0, d1 := hResp.Devices[0], hResp.Devices[1]
	if d0.Name != "nvme0n1" || d0.Kind != "emmc_nvme_bridge" || d0.Role != "主系统盘" || !d0.SMARTAvailable {
		t.Fatalf("unexpected primary BayHub device: %+v", d0)
	}
	if d1.Name != "nvme0n2" || d1.Kind != "emmc_nvme_bridge" || d1.Role != "双系统备盘" {
		t.Fatalf("unexpected backup BayHub device: %+v", d1)
	}
	if d0.Health.Level != "ok" || d0.Health.UsedPercent != 5 || d0.AvailableSpare == nil || *d0.AvailableSpare != 100 {
		t.Fatalf("unexpected primary health metrics: %+v", d0)
	}
	if d0.TotalWrittenBytes != 37168002*512000 || d0.PowerOnHours != 16752 || d0.TempC != 35 || d0.ManufacturerName != "Samsung" {
		t.Fatalf("unexpected primary SMART fields: written=%d hours=%d temp=%.1f mfr=%q", d0.TotalWrittenBytes, d0.PowerOnHours, d0.TempC, d0.ManufacturerName)
	}
	if d0.EstTotalTBW == nil || *d0.EstTotalTBW < 370 || *d0.EstTotalTBW > 390 {
		t.Fatalf("expected ~380.6 TBW estimate for Z423, got %v", d0.EstTotalTBW)
	}
	if d0.EstRemainDays == nil || *d0.EstRemainDays < 12000 {
		t.Fatalf("expected >12000 remaining days (~36 years), got %v", d0.EstRemainDays)
	}

	// 2. 验证 /api/diskio 能采集 nvme0n1 及其 5 个分区与极空间挂载路径（含 /zspace/applications/logs）
	s.sampleDiskIO()
	s.ioMu.Lock()
	s.ioLastAt = time.Now().Add(-5 * time.Second)
	s.ioCum["nvme0n1"][0].Time = time.Now().Add(-5 * time.Second)
	s.ioCum["nvme0n1p5"][0].Time = time.Now().Add(-5 * time.Second)
	s.ioMu.Unlock()
	setDiskstats(208192, 106144) // +4 MiB on main, +3 MiB on logs partition
	s.sampleDiskIO()

	ioRec := httptest.NewRecorder()
	s.handleDiskIO(ioRec, httptest.NewRequest(http.MethodGet, "/api/diskio", nil))
	var ioResp struct {
		Devices []diskIODevice `json:"devices"`
	}
	if err := json.Unmarshal(ioRec.Body.Bytes(), &ioResp); err != nil {
		t.Fatalf("decode diskio: %v", err)
	}
	foundLogsMount := false
	foundMainIO := false
	for _, dev := range ioResp.Devices {
		if dev.Device == "nvme0n1" && dev.Write24hMiB >= 3.9 && dev.DWPD24h != nil && *dev.DWPD24h > 0 {
			foundMainIO = true
		}
		if dev.Device == "nvme0n1p5" && dev.MountPoint == "/zspace/applications/logs" && dev.Write24hMiB >= 2.9 {
			foundLogsMount = true
		}
	}
	if !foundMainIO || !foundLogsMount {
		t.Fatalf("expected nvme0n1 main IO and /zspace/applications/logs partition, got %+v", ioResp.Devices)
	}

	// 3. 验证 /api/system 正确标注系统盘角色，且不误标用户 1TB NVMe 数据盘
	sysRec := httptest.NewRecorder()
	s.handleSystem(sysRec, httptest.NewRequest(http.MethodGet, "/api/system", nil))
	var sysResp health.SystemInfo
	if err := json.Unmarshal(sysRec.Body.Bytes(), &sysResp); err != nil {
		t.Fatalf("decode system: %v", err)
	}
	roleMap := map[string]health.DiskSMART{}
	for _, d := range sysResp.Disks {
		roleMap[filepath.Base(d.Device)] = d
	}
	if !roleMap["nvme0n1"].IsBridgedEMMC || roleMap["nvme0n1"].SystemRole != "板载 eMMC 主系统盘" {
		t.Fatalf("expected nvme0n1 primary bridged role, got %+v", roleMap["nvme0n1"])
	}
	if !roleMap["nvme0n2"].IsBridgedEMMC || roleMap["nvme0n2"].SystemRole != "板载 eMMC 双系统备盘" {
		t.Fatalf("expected nvme0n2 backup bridged role, got %+v", roleMap["nvme0n2"])
	}
	if roleMap["nvme2n1"].IsSystemDisk || roleMap["nvme2n1"].IsBridgedEMMC || roleMap["nvme2n1"].SystemRole != "" {
		t.Fatalf("user 1TB data SSD must not be tagged as system disk: %+v", roleMap["nvme2n1"])
	}

	// 4. 验证 /api/report 脱敏输出包含完整 BayHub 字段且不泄露序列号
	repRec := httptest.NewRecorder()
	s.handleReport(repRec, httptest.NewRequest(http.MethodGet, "/api/report", nil))
	if strings.Contains(repRec.Body.String(), "TESTBAYHUBSERIAL0001") {
		t.Fatalf("report leaked serial number!")
	}
	var rep SanitizedReport
	if err := json.Unmarshal(repRec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(rep.EMMC) != 2 || rep.EMMC[0].Kind != "emmc_nvme_bridge" || rep.EMMC[0].UsedPercent != 5 || rep.OverallLevel != "ok" {
		t.Fatalf("unexpected Z423 report payload: %+v", rep.EMMC)
	}

	// 5. 验证 /api/history 和 /api/stats/daily 记录了 used_percent=5
	stRec := httptest.NewRecorder()
	s.handleStatsDaily(stRec, httptest.NewRequest(http.MethodGet, "/api/stats/daily?device=nvme0n1&days=7", nil))
	if !strings.Contains(stRec.Body.String(), `"used_percent":5`) {
		t.Fatalf("expected used_percent:5 in daily stats, got %s", stRec.Body.String())
	}
}

// TestGenericSATASystemDiskFallback 验证无板载 eMMC、系统装在 SATA SSD（如飞牛/群晖）时的顶部自动接管与 sda1/sda2 分区追踪。
func TestGenericSATASystemDiskFallback(t *testing.T) {
	used := 14
	disks := []health.DiskSMART{
		{
			Device:        "/dev/sda",
			Model:         "Intel SSDSC2KB240G8",
			Kind:          "SATA SSD",
			CapacityBytes: 240 * 1e9,
			TempC:         36,
			PowerOnHours:  4200,
			UsedPercent:   &used,
			HealthLevel:   "ok",
			Available:     true,
		},
		{
			Device:        "/dev/sdb",
			Model:         "WDC WD40EFZX",
			Kind:          "HDD",
			CapacityBytes: 4000 * 1e9,
			HealthLevel:   "ok",
			Available:     true,
		},
	}
	mounts := map[string][]string{
		"sda1": {"/boot/efi"},
		"sda2": {"/"},
		"sdb1": {"/vol1"},
	}

	top, roles := classifyAndBuildSystemDevices(nil, disks, mounts)
	if len(top) != 1 || top[0].Name != "sda" || top[0].Kind != "sata_sys" || top[0].Role != "系统盘" || top[0].Health.UsedPercent != 14 {
		t.Fatalf("unexpected generic SATA system disk fallback: %+v", top)
	}
	if !roles["sda"].IsSystemDisk || roles["sda"].IsBridgedEMMC || roles["sdb"].IsSystemDisk {
		t.Fatalf("unexpected role map: %+v", roles)
	}

	// 若机器本身有原生 mmcblk0，则原生 eMMC 保持绝对优先
	native := []emmc.Device{{Name: "mmcblk0", Kind: "emmc", Health: emmc.Health{Level: "ok"}}}
	topNative, _ := classifyAndBuildSystemDevices(native, disks, mounts)
	if len(topNative) != 1 || topNative[0].Name != "mmcblk0" {
		t.Fatalf("native eMMC must keep top priority, got %+v", topNative)
	}
}

// TestZ423BayHubWithoutPrivilegedDegradesGracefully 验证未开 privileged 时 Z423 仍能在顶部识别出双 BayHub eMMC 并友好提示授权。
func TestZ423BayHubWithoutPrivilegedDegradesGracefully(t *testing.T) {
	disks := []health.DiskSMART{
		{
			Device:        "/dev/nvme0n1",
			Model:         "BAYHUB Samsung-BJTD4R-0x0003-32GB",
			Kind:          "NVMe SSD",
			CapacityBytes: 31268536320,
			Available:     false,
			HealthLevel:   "unknown",
			Note:          "permission denied",
		},
	}
	mounts := map[string][]string{"nvme0n1p3": {"/"}}
	top, roles := classifyAndBuildSystemDevices(nil, disks, mounts)
	if len(top) != 1 || top[0].Kind != "emmc_nvme_bridge" || top[0].SMARTAvailable || top[0].Health.Level != "unknown" {
		t.Fatalf("expected graceful non-privileged BayHub detection, got %+v", top)
	}
	if !roles["nvme0n1"].IsBridgedEMMC {
		t.Fatalf("expected bridged eMMC role even without privileged, got %+v", roles)
	}
}
