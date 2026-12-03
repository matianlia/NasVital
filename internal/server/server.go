// Package server 提供 EmmcGuard 的 HTTP 接口：实时健康数据、历史趋势、静态前端。
package server

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"emmcguard/internal/diskstats"
	"emmcguard/internal/emmc"
	"emmcguard/internal/health"
	"emmcguard/internal/iotop"
	"emmcguard/internal/store"
	"emmcguard/internal/writeattribution"
)

// Config 是启动服务所需的配置。
type Config struct {
	AttributionDisk string
	AttributionPath string
	CronTrace       bool
	Listen          string        // 监听地址，如 ":5000"
	SysRoot         string        // 挂载进容器的主机 /sys 路径，如 "/host/sys"
	ProcRoot        string        // 挂载进容器的主机 /proc 路径，如 "/host/proc"（用于实时写入速率/IOPS 统计）
	DataDir         string        // 历史数据落盘目录
	ScanInterval    time.Duration // 后台扫描间隔
	Retain          time.Duration // 历史保留时长
	MinGap          time.Duration // 同设备落盘最小间隔
	WebFS           fs.FS         // 内嵌的前端静态文件
	Version         string
	Demo            bool // 演示模式：用虚构数据展示界面，不读取真实硬件（预览/开发用，生产不要开启）
}

// Server 持有运行时状态：最近一次扫描结果的缓存，以及历史存储。
type Server struct {
	cfg          Config
	hist         *store.History
	dailyIO      *store.DailyIOStore
	smartDaily   *store.DiskSmartStore
	writersDaily *store.WritersDailyStore
	settings     *store.SettingsStore
	mu           sync.RWMutex
	last         []emmc.Device
	lastErr      string
	lastAt       time.Time

	// 实时写入统计（独立于上面的寿命寄存器扫描，采样频率更高）。
	ioMu      sync.Mutex
	ioLastRaw map[string]diskstats.RawStat
	ioLastAt  time.Time
	ioSeries  map[string][]ioPoint  // 设备名 -> 最近若干个采样点（用于画速率/IOPS 折线图）
	ioCum     map[string][]cumPoint // 设备名 -> 最近 24 小时的累计写入字节数快照（用于算 24h 总写入量/DWPD）

	iotopSampler       *iotop.Sampler
	attribution        *writeattribution.Monitor
	cronInspector      writeattribution.CronInspector
	lastAttributionHit atomic.Int64
	lastCronHit        atomic.Int64

	sysSampler  *health.Sampler
	sysMu       sync.RWMutex
	sysLast     health.SystemInfo
	sysSeries   []health.SystemPoint
	lastSMARTAt time.Time

	startedAt      time.Time
	lastWebHit     atomic.Int64 // Unix 秒：最近一次前端请求时间，用于无人访问自动降频省电
	lastWritersHit atomic.Int64 // Unix 秒：最近一次请求 /api/writers 时间，30s 无访问即暂停 /proc/<pid>/io 遍历
	stopCh         chan struct{}
	stopOnce       sync.Once
	httpSrv        *http.Server

	consentMu sync.Mutex
}

type ioPoint struct {
	Time time.Time
	Bps  float64 // 写入速率，字节/秒
	Iops float64
}

type cumPoint struct {
	Time  time.Time
	Bytes uint64
}

// New 构造并立即执行一次扫描，确保启动后第一个请求就有数据可用。
func New(cfg Config) (*Server, error) {
	settingsStore, err := store.OpenSettings(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	st := settingsStore.Get()
	retainDays := st.RetentionDays
	if retainDays <= 0 {
		retainDays = 180
	}
	retainDur := time.Duration(retainDays) * 24 * time.Hour

	h, err := store.Open(cfg.DataDir, retainDur, cfg.MinGap)
	if err != nil {
		return nil, err
	}
	dailyIO, err := store.OpenDailyIO(cfg.DataDir, retainDays)
	if err != nil {
		return nil, err
	}
	dailyIO.SetFlushInterval(time.Duration(st.FlushIntervalMin) * time.Minute)

	smartDaily, err := store.OpenDiskSmart(cfg.DataDir, retainDays)
	if err != nil {
		return nil, err
	}
	writersDaily, err := store.OpenWritersDaily(cfg.DataDir, retainDays)
	if err != nil {
		return nil, err
	}
	writersDaily.SetFlushInterval(time.Duration(st.FlushIntervalMin) * time.Minute)
	s := &Server{
		cfg:          cfg,
		hist:         h,
		dailyIO:      dailyIO,
		smartDaily:   smartDaily,
		writersDaily: writersDaily,
		settings:     settingsStore,
		ioLastRaw:    make(map[string]diskstats.RawStat),
		ioSeries:     make(map[string][]ioPoint),
		ioCum:        make(map[string][]cumPoint),
		iotopSampler: iotop.NewSampler(),
		sysSampler:   health.NewSampler(),
		startedAt:    time.Now(),
		stopCh:       make(chan struct{}),
	}
	if cfg.Demo {
		s.seedDemoHistory()
		s.seedDemoDailyIO()
		writersDaily.SeedDemo(time.Now())
	} else {
		s.attribution, err = writeattribution.New(cfg.ProcRoot, cfg.SysRoot, cfg.AttributionDisk, cfg.AttributionPath)
		if err != nil {
			return nil, err
		}
		s.sampleSystem(true)
	}
	s.scanOnce()
	return s, nil
}

// applyStorageSettings 将设置中的保存时长与落盘合并周期实时应用到三个持久化存储。
func (s *Server) applyStorageSettings(st store.Settings, pruneNow bool) {
	days := st.RetentionDays
	if days <= 0 {
		days = 180
	}
	if s.hist != nil {
		s.hist.SetRetain(time.Duration(days) * 24 * time.Hour)
	}
	if s.dailyIO != nil {
		s.dailyIO.SetRetainDays(days)
		s.dailyIO.SetFlushInterval(time.Duration(st.FlushIntervalMin) * time.Minute)
	}
	if s.smartDaily != nil {
		s.smartDaily.SetRetainDays(days)
	}
	if s.writersDaily != nil {
		s.writersDaily.SetRetainDays(days)
		s.writersDaily.SetFlushInterval(time.Duration(st.FlushIntervalMin) * time.Minute)
	}
	if !st.EnableProcessIO && s.iotopSampler != nil {
		s.iotopSampler.Reset()
	}
	if pruneNow {
		s.pruneAll()
	}
}

func (s *Server) pruneAll() {
	if s.hist != nil {
		if err := s.hist.Prune(); err != nil {
			log.Printf("清理 eMMC 历史失败：%v", err)
		}
	}
	if s.dailyIO != nil {
		if err := s.dailyIO.Prune(); err != nil {
			log.Printf("清理日写入记录失败：%v", err)
		}
	}
	if s.smartDaily != nil {
		if err := s.smartDaily.Prune(); err != nil {
			log.Printf("清理物理盘 SMART 历史失败：%v", err)
		}
	}
	if s.writersDaily != nil {
		if err := s.writersDaily.Prune(); err != nil {
			log.Printf("清理进程写入排行历史失败：%v", err)
		}
	}
}

// Close 优雅停止后台循环并立即把未落盘的当日写入计数刷盘保存，防止容器停止丢数。
func (s *Server) Close() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	if s.dailyIO != nil {
		_ = s.dailyIO.Flush()
	}
	if s.writersDaily != nil {
		_ = s.writersDaily.Flush()
	}
}

// Shutdown 优雅关闭 HTTP 服务并持久化内存缓冲。
func (s *Server) Shutdown(ctx context.Context) error {
	var err error
	if s.httpSrv != nil {
		err = s.httpSrv.Shutdown(ctx)
	}
	s.Close()
	return err
}

func (s *Server) markWebActivity() {
	s.lastWebHit.Store(time.Now().Unix())
}

func (s *Server) isIdlePowerSave(windowSec int64) bool {
	if s.settings != nil && !s.settings.Get().IdlePowerSave {
		return false
	}
	last := s.lastWebHit.Load()
	if last == 0 {
		return true
	}
	return time.Now().Unix()-last > windowSec
}

// Run 启动后台扫描循环与 HTTP 服务，阻塞直到出错或优雅关闭。
func (s *Server) Run() error {
	go s.scanLoop()
	go s.pruneLoop()
	go s.diskIOLoop()
	go s.systemLoop()
	go s.writersLoop()
	if s.attribution != nil {
		go s.attributionLoop()
		go s.cronWriteLoop()
		if s.cfg.CronTrace {
			go s.attribution.RunCronTrace(s.stopCh, func() bool { return s.settings.Get().EnableProcessIO })
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/scan", s.handleScan)
	mux.HandleFunc("/api/consent", s.handleConsent)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/runtime", s.handleRuntime)
	mux.HandleFunc("/api/maintenance/prune", s.handleMaintenancePrune)
	mux.HandleFunc("/api/history", s.handleHistory)
	mux.HandleFunc("/api/version", s.handleVersion)
	mux.HandleFunc("/api/stats/daily", s.handleStatsDaily)
	mux.HandleFunc("/api/stats/monthly", s.handleStatsMonthly)
	mux.HandleFunc("/api/events/recent", s.handleEventsRecent)
	mux.HandleFunc("/api/system", s.handleSystem)
	mux.HandleFunc("/api/diskio", s.handleDiskIO)
	mux.HandleFunc("/api/daily-io", s.handleDailyIO)
	mux.HandleFunc("/api/writers", s.handleWriters)
	mux.HandleFunc("/api/write-attribution", s.handleWriteAttribution)
	mux.HandleFunc("/api/write-attribution/history", s.handleWriteHistory)
	mux.HandleFunc("/api/write-attribution/cron", s.handleAttributionCron)
	mux.HandleFunc("/api/write-attribution/cron/task", s.handleAttributionCronTask)
	mux.HandleFunc("/api/report", s.handleReport)
	mux.Handle("/", s.staticHandler(http.FileServer(http.FS(s.cfg.WebFS))))

	s.httpSrv = &http.Server{
		Addr:              s.cfg.Listen,
		Handler:           s.logMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("NasVital (EmmcGuard) %s 正在监听 %s", s.cfg.Version, s.cfg.Listen)
	err := s.httpSrv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (s *Server) scanLoop() {
	t := time.NewTicker(s.cfg.ScanInterval)
	defer t.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-t.C:
			s.scanOnce()
		}
	}
}

func (s *Server) pruneLoop() {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-t.C:
			s.pruneAll()
		}
	}
}

func (s *Server) scanOnce() {
	var devices []emmc.Device
	var err error
	if s.cfg.Demo {
		devices = emmc.DemoDevices()
	} else {
		var nativeDevices []emmc.Device
		nativeDevices, err = emmc.ScanDevices(s.cfg.SysRoot)
		if err == nil {
			s.sysMu.RLock()
			sysDisks := make([]health.DiskSMART, len(s.sysLast.Disks))
			copy(sysDisks, s.sysLast.Disks)
			s.sysMu.RUnlock()

			allMounts := iotop.ResolveAllMounts(s.cfg.ProcRoot)
			var roles map[string]sysDiskRole
			devices, roles = classifyAndBuildSystemDevices(nativeDevices, sysDisks, allMounts)
			if len(roles) > 0 {
				s.sysMu.Lock()
				applyRolesToDisks(s.sysLast.Disks, roles)
				s.sysMu.Unlock()
			}
		}
	}
	now := time.Now()

	s.mu.Lock()
	s.lastAt = now
	if err != nil {
		s.lastErr = err.Error()
		log.Printf("扫描 eMMC 设备失败：%v", err)
	} else {
		s.lastErr = ""
		s.last = devices
	}
	s.mu.Unlock()

	if err != nil {
		return
	}
	for _, d := range devices {
		samp := store.Sample{
			Time:         now,
			Device:       d.Name,
			LifeTimeTypA: d.LifeTimeTypA,
			LifeTimeTypB: d.LifeTimeTypB,
			PreEOLInfo:   d.PreEOLInfo,
			Level:        d.Health.Level,
		}
		if d.Health.UsedPercent >= 0 {
			u := d.Health.UsedPercent
			samp.UsedPercent = &u
		}
		if err := s.hist.Append(samp); err != nil {
			log.Printf("记录设备 %s 历史失败：%v", d.Name, err)
		}
	}
}

func applyRolesToDisks(disks []health.DiskSMART, roles map[string]sysDiskRole) {
	for i := range disks {
		short := filepath.Base(strings.TrimSpace(disks[i].Device))
		if r, ok := roles[short]; ok {
			disks[i].IsSystemDisk = r.IsSystemDisk
			disks[i].IsBridgedEMMC = r.IsBridgedEMMC
			disks[i].SystemRole = r.RoleLabel
		} else {
			disks[i].IsSystemDisk = false
			disks[i].IsBridgedEMMC = false
			disks[i].SystemRole = ""
		}
	}
}

type healthResponse struct {
	GeneratedAt time.Time     `json:"generated_at"`
	Devices     []emmc.Device `json:"devices"`
	Error       string        `json:"error,omitempty"`
	Overall     string        `json:"overall"` // 全机汇总等级：ok/warn/crit/unknown
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	devices := s.last
	errMsg := s.lastErr
	at := s.lastAt
	s.mu.RUnlock()

	resp := healthResponse{GeneratedAt: at, Devices: devices, Error: errMsg, Overall: overallLevel(devices)}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 POST"})
		return
	}
	s.mu.RLock()
	tooSoon := !s.lastAt.IsZero() && time.Since(s.lastAt) < 3*time.Second
	s.mu.RUnlock()
	if !tooSoon {
		s.scanOnce()
		if !s.cfg.Demo {
			go s.sampleSystem(true)
		}
	}
	s.handleHealth(w, r)
}

func (s *Server) staticHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func overallLevel(devices []emmc.Device) string {
	rank := map[string]int{"unknown": 0, "ok": 1, "warn": 2, "crit": 3}
	worst := "unknown"
	for _, d := range devices {
		if rank[d.Health.Level] > rank[worst] {
			worst = d.Health.Level
		}
	}
	return worst
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	device := r.URL.Query().Get("device")
	if device == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 device 参数"})
		return
	}
	window := 90 * 24 * time.Hour
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			window = time.Duration(n) * 24 * time.Hour
		}
	}
	samples := s.hist.Recent(device, window)
	writeJSON(w, http.StatusOK, map[string]any{"device": device, "samples": samples})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": s.cfg.Version})
}

type consentState struct {
	Accepted   bool   `json:"accepted"`
	AcceptedAt string `json:"accepted_at,omitempty"`
	Version    string `json:"version"`
}

func (s *Server) handleConsent(w http.ResponseWriter, r *http.Request) {
	const consentVer = "1"
	p := filepath.Join(s.cfg.DataDir, "consent.json")

	s.consentMu.Lock()
	defer s.consentMu.Unlock()

	if r.Method == http.MethodPost {
		st := consentState{
			Accepted:   true,
			AcceptedAt: time.Now().Format(time.RFC3339),
			Version:    consentVer,
		}
		if err := os.MkdirAll(s.cfg.DataDir, 0o755); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		b, _ := json.MarshalIndent(st, "", "  ")
		if err := os.WriteFile(p, b, 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, st)
		return
	}

	b, err := os.ReadFile(p)
	if err != nil {
		writeJSON(w, http.StatusOK, consentState{Accepted: false, Version: consentVer})
		return
	}
	var st consentState
	if err := json.Unmarshal(b, &st); err != nil || st.Version != consentVer {
		writeJSON(w, http.StatusOK, consentState{Accepted: false, Version: consentVer})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logMiddleware 在开启 QuietAccessLog 时屏蔽常规 GET 2xx/3xx 轮询日志，避免容器日志刷爆系统盘；
// 始终保留错误响应（>=400）与非 GET 操作日志。
func (s *Server) logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		quiet := true
		if s.settings != nil {
			quiet = s.settings.Get().QuietAccessLog
		}
		if quiet && r.Method == http.MethodGet && rec.status < 400 {
			return
		}
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

func (s *Server) handleStatsDaily(w http.ResponseWriter, r *http.Request) {
	device := r.URL.Query().Get("device")
	if device == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 device 参数"})
		return
	}
	days := 90
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	stats := s.hist.DailyStats(device, days)
	writeJSON(w, http.StatusOK, map[string]any{"device": device, "stats": stats})
}

func (s *Server) handleStatsMonthly(w http.ResponseWriter, r *http.Request) {
	device := r.URL.Query().Get("device")
	if device == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 device 参数"})
		return
	}
	months := 12
	if v := r.URL.Query().Get("months"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			months = n
		}
	}
	stats := s.hist.MonthlyStats(device, months)
	writeJSON(w, http.StatusOK, map[string]any{"device": device, "stats": stats})
}

// recentEvent 是 /api/events/recent 返回给前端的扁平结构，字段名与前端 app.js 的渲染逻辑保持一致。
type recentEvent struct {
	Time         time.Time `json:"time"`
	Device       string    `json:"device"`
	Level        string    `json:"level"`
	LifeTimeTypA int       `json:"life_time_typ_a,omitempty"`
	LifeTimeTypB int       `json:"life_time_typ_b,omitempty"`
	PreEOLInfo   int       `json:"pre_eol_info,omitempty"`
	UsedPercent  *int      `json:"used_percent,omitempty"`
}

func (s *Server) handleEventsRecent(w http.ResponseWriter, r *http.Request) {
	device := r.URL.Query().Get("device")
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	var samples []store.Sample
	if device == "" || device == "all" {
		samples = s.hist.RecentAll(limit)
		device = "all"
	} else {
		samples = s.hist.RecentN(device, limit)
	}
	events := make([]recentEvent, 0, len(samples))
	for _, smp := range samples {
		events = append(events, recentEvent{
			Time:         smp.Time,
			Device:       smp.Device,
			Level:        smp.Level,
			LifeTimeTypA: smp.LifeTimeTypA,
			LifeTimeTypB: smp.LifeTimeTypB,
			PreEOLInfo:   smp.PreEOLInfo,
			UsedPercent:  smp.UsedPercent,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"device": device, "events": events})
}

// handleSystem 返回实时主机系统负载、历史负载曲线、温湿度风扇传感器及物理磁盘 SMART 健康度。
func (s *Server) handleSystem(w http.ResponseWriter, r *http.Request) {
	s.markWebActivity()
	if s.cfg.Demo {
		writeJSON(w, http.StatusOK, demoSystemSnapshot())
		return
	}
	s.sysMu.RLock()
	hasSample := !s.sysLast.GeneratedAt.IsZero()
	info := s.sysLast
	series := make([]health.SystemPoint, len(s.sysSeries))
	copy(series, s.sysSeries)
	s.sysMu.RUnlock()

	if !hasSample {
		s.sampleSystem(true)
		s.sysMu.RLock()
		info = s.sysLast
		series = make([]health.SystemPoint, len(s.sysSeries))
		copy(series, s.sysSeries)
		s.sysMu.RUnlock()
	}
	info.Series = series
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) systemLoop() {
	if s.cfg.Demo {
		return
	}
	smartGap := s.cfg.ScanInterval
	if smartGap < time.Minute {
		smartGap = time.Minute
	}
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	var lastTick time.Time
	for {
		select {
		case <-s.stopCh:
			return
		case now := <-t.C:
			s.sysMu.RLock()
			withSMART := s.lastSMARTAt.IsZero() || time.Since(s.lastSMARTAt) >= smartGap
			s.sysMu.RUnlock()
			// 无人查看页面超 60 秒且无需刷 SMART 时，自动降频至 30 秒采样以节省 CPU
			if !withSMART && s.isIdlePowerSave(60) && !lastTick.IsZero() && now.Sub(lastTick) < 30*time.Second {
				continue
			}
			lastTick = now
			s.sampleSystem(withSMART)
		}
	}
}

func (s *Server) probeOptions() health.ProbeOptions {
	st := store.DefaultSettings()
	if s.settings != nil {
		st = s.settings.Get()
	}
	return health.ProbeOptions{
		RespectStandby: st.RespectStandby,
		TempWarnHDD:    st.TempWarnHDD,
		TempWarnNVMe:   st.TempWarnNVMe,
	}
}

func (s *Server) sampleSystem(withSMART bool) {
	if s.sysSampler == nil {
		s.sysSampler = health.NewSampler()
	}
	opts := s.probeOptions()
	info := s.sysSampler.SampleWithOptions(s.cfg.SysRoot, s.cfg.ProcRoot, withSMART, opts)

	// 持久化每日磁盘 SMART 快照并附加 7 天增量 + 长期日均写入 + 寿命预估
	today := info.GeneratedAt.Local().Format("2006-01-02")
	for i := range info.Disks {
		d := &info.Disks[i]
		short := filepath.Base(d.Device)
		if s.dailyIO != nil {
			sum := s.dailyIO.Summary(short, 30, nil)
			d.DailyWriteAvgBytes = sum.StableDailyBytes
			d.TrackedDays = sum.TrackedDays
		}
		if d.Available && s.smartDaily != nil {
			snap := store.DiskSmartDay{
				Date:                  today,
				Device:                d.Device,
				Model:                 d.Model,
				TempMaxC:              d.TempC,
				PowerOnHours:          d.PowerOnHours,
				UsedPercent:           d.UsedPercent,
				AvailableSpare:        d.AvailableSpare,
				TotalWrittenBytes:     d.TotalWrittenBytes,
				ReallocatedSectorCt:   d.ReallocatedSectorCt,
				PendingSectorCt:       d.PendingSectorCt,
				UncorrectableSectorCt: d.UncorrectableSectorCt,
				UDMACRCErrorCt:        d.UDMACRCErrorCt,
				StartStopCount:        d.StartStopCount,
				PowerCycleCount:       d.PowerCycleCount,
				LoadCycleCount:        d.LoadCycleCount,
			}
			if withSMART {
				_ = s.smartDaily.Record(snap)
			}
			delta := s.smartDaily.Delta(d.Device, snap, 7)
			d.BaselineDays = delta.BaselineDays
			d.ReallocatedDelta7d = delta.ReallocatedDelta
			d.PendingDelta7d = delta.PendingDelta
			d.UncorrectableDelta7d = delta.UncorrectableDelta
			d.CRCDelta7d = delta.CRCDelta
			d.LoadCycleDelta7d = delta.LoadCycleDelta
			health.EnrichDiskAssessment(d, opts)
		}
	}

	// 同步标注物理盘中的系统盘 / BayHub 桥接 eMMC 徽章，避免每 2 秒采样覆盖掉角色字段
	s.mu.RLock()
	var nativeHint []emmc.Device
	for _, d := range s.last {
		if d.Kind == "" || d.Kind == "emmc" {
			nativeHint = append(nativeHint, d)
		}
	}
	s.mu.RUnlock()
	allMounts := iotop.ResolveAllMounts(s.cfg.ProcRoot)
	_, roles := classifyAndBuildSystemDevices(nativeHint, info.Disks, allMounts)
	applyRolesToDisks(info.Disks, roles)

	s.sysMu.Lock()
	s.sysLast = info
	if withSMART {
		s.lastSMARTAt = info.GeneratedAt
	}
	pt := health.SystemPoint{
		Time:          info.GeneratedAt,
		CPUPercent:    info.CPU.UsagePercent,
		UserPercent:   info.CPU.UserPercent,
		SystemPercent: info.CPU.SystemPercent,
		IOWaitPercent: info.CPU.IOWaitPercent,
		MemPercent:    info.Memory.UsagePercent,
		RxBps:         info.Network.RxBytesPerSec,
		TxBps:         info.Network.TxBytesPerSec,
		Load1:         info.CPU.Load1,
	}
	const maxSysSeries = 120
	if len(s.sysSeries) < maxSysSeries {
		s.sysSeries = append(s.sysSeries, pt)
	} else {
		// 原地前移覆盖，彻底杜绝 Go 切片底层数组头部滞留增长
		copy(s.sysSeries, s.sysSeries[1:])
		s.sysSeries[maxSysSeries-1] = pt
	}
	s.sysMu.Unlock()

	// 若当前处于桥接 eMMC 或 NVMe/SATA 系统盘模式，SMART 刷新完成后立即同步顶部驾驶舱数据
	if withSMART && !s.cfg.Demo {
		s.mu.RLock()
		shouldSyncTop := !s.lastAt.IsZero() && (len(s.last) == 0 || (len(s.last) > 0 && s.last[0].Kind != "" && s.last[0].Kind != "emmc"))
		s.mu.RUnlock()
		if shouldSyncTop {
			s.scanOnce()
		}
	}
}

func (s *Server) sampleWritersAndRecord(inspectFiles bool) iotop.Snapshot {
	snap, deltas := s.iotopSampler.SampleWithDeltas(s.cfg.ProcRoot, inspectFiles)
	if s.writersDaily != nil && len(deltas) > 0 {
		storeDeltas := make([]store.WriterDelta, 0, len(deltas))
		for _, d := range deltas {
			storeDeltas = append(storeDeltas, store.WriterDelta{
				Key:        d.Key,
				Name:       d.Name,
				Container:  d.Container,
				Category:   d.Category,
				Command:    d.Command,
				DeltaBytes: d.DeltaBytes,
				BootTotal:  d.BootTotal,
			})
		}
		s.writersDaily.RecordDeltas(snap.GeneratedAt, storeDeltas)
	}
	return snap
}

func (s *Server) writersLoop() {
	if s.cfg.Demo {
		return
	}
	// 启动时先建立一次基线（不扫 fd），避免首分钟丢失进程写入增量
	if s.settings == nil || s.settings.Get().EnableProcessIO {
		s.sampleWritersAndRecord(false)
	}
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	var lastIdleTick time.Time
	for {
		select {
		case <-s.stopCh:
			return
		case now := <-t.C:
			st := store.DefaultSettings()
			if s.settings != nil {
				st = s.settings.Get()
			}
			if !st.EnableProcessIO {
				s.iotopSampler.Reset()
				continue
			}
			// 无人查看页面超 30 秒时自动降频为每 60 秒低耗采样（且跳过 /proc/<pid>/fd 扫描），
			// 既极省 CPU，又能 24 小时持续累计「今日 / 本月 / 总累计」进程写入排行不丢数。
			if st.IdlePowerSave {
				lastW := s.lastWritersHit.Load()
				if lastW == 0 || now.Unix()-lastW > 30 {
					if !lastIdleTick.IsZero() && now.Sub(lastIdleTick) < 60*time.Second {
						continue
					}
					lastIdleTick = now
					s.sampleWritersAndRecord(false)
					continue
				}
			}
			lastIdleTick = now
			s.sampleWritersAndRecord(true)
		}
	}
}

func (s *Server) handleWriters(w http.ResponseWriter, r *http.Request) {
	s.markWebActivity()
	s.lastWritersHit.Store(time.Now().Unix())
	period := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("period")))
	switch period {
	case "day", "month", "total":
	default:
		period = "live"
	}

	if s.settings != nil && !s.settings.Get().EnableProcessIO {
		writeJSON(w, http.StatusOK, iotop.Snapshot{
			GeneratedAt: time.Now(),
			Available:   false,
			Period:      period,
			Note:        "已在「设置」中关闭进程写入排行追踪以节省 CPU，如需排查写入元凶请重新开启",
		})
		return
	}

	var liveSnap iotop.Snapshot
	if s.cfg.Demo {
		liveSnap = iotop.DemoSnapshot()
	} else {
		liveSnap = s.iotopSampler.Last()
		if liveSnap.GeneratedAt.IsZero() || time.Since(liveSnap.GeneratedAt) > 10*time.Second {
			liveSnap = s.sampleWritersAndRecord(true)
		}
	}

	if period == "live" {
		liveSnap.Period = "live"
		liveSnap.PeriodLabel = "实时写入速率"
		writeJSON(w, http.StatusOK, liveSnap)
		return
	}

	// 今日 / 本月 / 总累计排行：从 writersDaily 读取持久化榜单，并叠加当前运行中进程的实时速率与活跃文件
	liveByKey := make(map[string]iotop.WriterProc, len(liveSnap.Writers))
	liveBootTotals := make(map[string]store.WriterDayRecord, len(liveSnap.Writers))
	for _, wp := range liveSnap.Writers {
		k := wp.Name + "|" + wp.Container
		if prev, ok := liveByKey[k]; ok {
			prev.WriteBytesPerSec += wp.WriteBytesPerSec
			prev.TotalWriteBytes += wp.TotalWriteBytes
			if len(prev.ActiveFiles) == 0 && len(wp.ActiveFiles) > 0 {
				prev.ActiveFiles = wp.ActiveFiles
			}
			liveByKey[k] = prev
		} else {
			liveByKey[k] = wp
		}
		bt := liveBootTotals[k]
		bt.Key = k
		bt.Name = wp.Name
		bt.Container = wp.Container
		bt.Category = wp.Category
		bt.Command = wp.Command
		bt.WrittenBytes += wp.TotalWriteBytes
		liveBootTotals[k] = bt
	}

	var entries []store.WriterRankEntry
	var periodLabel string
	var trackedDays int
	if s.writersDaily != nil {
		entries, periodLabel, trackedDays = s.writersDaily.Top(period, time.Now(), liveBootTotals, 10)
	}

	writers := make([]iotop.WriterProc, 0, len(entries))
	for _, e := range entries {
		wp := iotop.WriterProc{
			Name:             e.Name,
			Command:          e.Command,
			Container:        e.Container,
			Category:         e.Category,
			PeriodWriteBytes: e.PeriodBytes,
			TotalWriteBytes:  e.AllTimeBytes,
		}
		if live, ok := liveByKey[e.Key]; ok {
			wp.PID = live.PID
			wp.WriteBytesPerSec = math.Round(live.WriteBytesPerSec*10) / 10
			wp.ActiveFiles = live.ActiveFiles
		}
		writers = append(writers, wp)
	}

	resp := iotop.Snapshot{
		GeneratedAt: time.Now(),
		Available:   liveSnap.Available || len(writers) > 0,
		Period:      period,
		PeriodLabel: periodLabel,
		TrackedDays: trackedDays,
		Mounts:      liveSnap.Mounts,
		Writers:     writers,
	}
	if !resp.Available {
		resp.Note = liveSnap.Note
	} else if len(writers) == 0 {
		resp.Note = "当前周期刚启动累计，持续运行几分钟后将自动呈现该周期写入排行"
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	s.markWebActivity()
	if s.settings == nil {
		writeJSON(w, http.StatusOK, store.DefaultSettings())
		return
	}
	if r.Method == http.MethodPost {
		prev := s.settings.Get()
		req := prev
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "配置格式无效：" + err.Error()})
			return
		}
		saved, err := s.settings.Save(req)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存配置失败：" + err.Error()})
			return
		}
		s.applyStorageSettings(saved, saved.RetentionDays < prev.RetentionDays)
		if !s.cfg.Demo {
			go s.sampleSystem(true)
		}
		writeJSON(w, http.StatusOK, saved)
		return
	}
	writeJSON(w, http.StatusOK, s.settings.Get())
}

type runtimeFileStat struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

type runtimeStats struct {
	HeapAllocBytes   uint64            `json:"heap_alloc_bytes"`
	SysBytes         uint64            `json:"sys_bytes"`
	NumGoroutine     int               `json:"num_goroutine"`
	UptimeSeconds    int64             `json:"uptime_seconds"`
	DataDirBytes     int64             `json:"data_dir_bytes"`
	DataFiles        []runtimeFileStat `json:"data_files"`
	SamplingMode     string            `json:"sampling_mode"` // "active" | "idle_powersave"
	RetentionDays    int               `json:"retention_days"`
	FlushIntervalMin int               `json:"flush_interval_min"`
}

func (s *Server) collectRuntimeStats() runtimeStats {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	var totalBytes int64
	var files []runtimeFileStat
	if entries, err := os.ReadDir(s.cfg.DataDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if fi, err := e.Info(); err == nil {
				totalBytes += fi.Size()
				files = append(files, runtimeFileStat{Name: e.Name(), Bytes: fi.Size()})
			}
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Bytes > files[j].Bytes })

	st := store.DefaultSettings()
	if s.settings != nil {
		st = s.settings.Get()
	}
	mode := "active"
	if s.isIdlePowerSave(60) {
		mode = "idle_powersave"
	}
	return runtimeStats{
		HeapAllocBytes:   ms.HeapAlloc,
		SysBytes:         ms.Sys,
		NumGoroutine:     runtime.NumGoroutine(),
		UptimeSeconds:    int64(time.Since(s.startedAt).Seconds()),
		DataDirBytes:     totalBytes,
		DataFiles:        files,
		SamplingMode:     mode,
		RetentionDays:    st.RetentionDays,
		FlushIntervalMin: st.FlushIntervalMin,
	}
}

func (s *Server) handleRuntime(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.collectRuntimeStats())
}

func (s *Server) handleMaintenancePrune(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 POST"})
		return
	}
	s.pruneAll()
	runtime.GC()
	writeJSON(w, http.StatusOK, s.collectRuntimeStats())
}

func (s *Server) handleDailyIO(w http.ResponseWriter, r *http.Request) {
	s.markWebActivity()
	device := strings.TrimSpace(r.URL.Query().Get("device"))
	// 物理盘前端可能传 /dev/nvme0n1 或 /dev/sda，自动提取 basename 与 diskstats 键保持一致
	if strings.HasPrefix(device, "/dev/") {
		device = filepath.Base(device)
	}
	if device == "" {
		s.mu.RLock()
		if len(s.last) > 0 {
			device = s.last[0].Name
		}
		s.mu.RUnlock()
	}
	if device == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 device 参数"})
		return
	}
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 365 {
			days = n
		}
	}
	var devSize int64
	s.mu.RLock()
	for _, d := range s.last {
		if d.Name == device {
			devSize = d.SizeBytes
			break
		}
	}
	s.mu.RUnlock()
	sum := s.dailyIO.Summary(device, days, s.hist, devSize)
	writeJSON(w, http.StatusOK, sum)
}

func (s *Server) seedDemoDailyIO() {
	if s.dailyIO == nil {
		return
	}
	now := time.Now()
	seedDev := func(dev string, totalDays int, baseGB float64, spikes map[int]float64) {
		if s.dailyIO.HasDevice(dev) {
			return
		}
		for i := totalDays - 1; i >= 0; i-- {
			d := now.AddDate(0, 0, -i).Local().Format("2006-01-02")
			gb := baseGB * (0.78 + 0.42*math.Abs(math.Sin(float64(i)*0.73+0.5)))
			if sp, ok := spikes[i]; ok {
				gb = sp
			}
			secs := int64(86400)
			if i == 0 {
				secs = int64(now.Hour()*3600 + now.Minute()*60 + now.Second())
				if secs < 3600 {
					secs = 3600
				}
				gb = gb * (float64(secs) / 86400.0)
			}
			s.dailyIO.SeedDay(dev, d, uint64(gb*1e9), secs)
		}
	}
	// 为 eMMC 与 4 块演示物理盘全部写入近 180 天记录，方便在前端切换 30/90/180/365 天与不同硬盘验证
	seedDev("mmcblk0（演示数据）", 180, 1.85, map[int]float64{8: 6.9, 44: 5.8, 112: 7.4})
	seedDev("mmcblk1（演示数据）", 180, 6.2, map[int]float64{5: 18.4, 52: 19.6})
	seedDev("nvme0n1", 180, 36.0, map[int]float64{12: 118.0, 68: 142.0})
	seedDev("sda", 180, 42.0, map[int]float64{6: 165.0, 81: 210.0})
	seedDev("sdb", 180, 18.0, map[int]float64{15: 62.0})
	seedDev("sdc", 180, 4.5, map[int]float64{22: 28.0})
	_ = s.dailyIO.Flush()
}

func demoSystemSnapshot() health.SystemInfo {
	base := health.DemoSystemInfo()
	now := time.Now()
	const n = 90
	series := make([]health.SystemPoint, 0, n)

	for i := n - 1; i >= 0; i-- {
		t := now.Add(-time.Duration(i*2) * time.Second)
		phase := float64(t.Unix()) / 13.0
		user := 15.2 + 5.6*math.Sin(phase) + 2.4*math.Cos(phase*2.1)
		sys := 4.8 + 1.5*math.Cos(phase*1.7)
		ioW := 3.6 + 2.8*math.Max(0, math.Sin(phase*1.3+0.9))
		if user < 3 {
			user = 3
		}
		if sys < 1.5 {
			sys = 1.5
		}
		totalCPU := math.Min(96, user+sys+ioW)
		mem := 44.2 + 1.8*math.Sin(phase*0.45) + 0.6*math.Cos(phase*1.9)
		rx := 2.6*1024*1024 + 1.4*1024*1024*math.Sin(phase*1.1+0.4)
		tx := 7.8*1024*1024 + 3.2*1024*1024*math.Cos(phase*0.85)
		if rx < 120*1024 {
			rx = 120 * 1024
		}
		if tx < 250*1024 {
			tx = 250 * 1024
		}
		load1 := math.Max(0.15, 0.62+0.28*math.Sin(phase*0.7))

		series = append(series, health.SystemPoint{
			Time:          t,
			CPUPercent:    math.Round(totalCPU*10) / 10,
			UserPercent:   math.Round(user*10) / 10,
			SystemPercent: math.Round(sys*10) / 10,
			IOWaitPercent: math.Round(ioW*10) / 10,
			MemPercent:    math.Round(mem*10) / 10,
			RxBps:         math.Round(rx),
			TxBps:         math.Round(tx),
			Load1:         math.Round(load1*100) / 100,
		})
	}

	if len(series) > 0 {
		last := series[len(series)-1]
		base.GeneratedAt = now
		base.UptimeSeconds = 18*86400 + 6*3600 + now.Unix()%3600
		base.CPU.UsagePercent = last.CPUPercent
		base.CPU.UserPercent = last.UserPercent
		base.CPU.SystemPercent = last.SystemPercent
		base.CPU.IOWaitPercent = last.IOWaitPercent
		base.CPU.Load1 = last.Load1
		base.CPU.Load5 = math.Round((last.Load1*0.86)*100) / 100
		base.CPU.Load15 = math.Round((last.Load1*0.78)*100) / 100

		base.Memory.UsagePercent = last.MemPercent
		base.Memory.UsedMB = int64(float64(base.Memory.TotalMB) * last.MemPercent / 100.0)
		base.Memory.AvailableMB = base.Memory.TotalMB - base.Memory.UsedMB

		base.Network.RxBytesPerSec = last.RxBps
		base.Network.TxBytesPerSec = last.TxBps
		if len(base.Network.Interfaces) > 0 {
			base.Network.Interfaces[0].RxBps = last.RxBps
			base.Network.Interfaces[0].TxBps = last.TxBps
		}

		// 让物理硬盘实时读写也在演示中轻微波动
		phaseNow := float64(now.Unix()) / 9.0
		for i := range base.Disks {
			mult := 0.82 + 0.28*math.Sin(phaseNow+float64(i)*1.3)
			base.Disks[i].ReadBytesPerSec = math.Round(base.Disks[i].ReadBytesPerSec * mult)
			base.Disks[i].WriteBytesPerSec = math.Round(base.Disks[i].WriteBytesPerSec * (0.85 + 0.25*math.Cos(phaseNow+float64(i))))
			base.Disks[i].IOPS = math.Round(base.Disks[i].IOPS*mult*10) / 10
		}
	}
	base.Series = series
	return base
}

// seedDemoHistory 为演示模式的虚构设备写入 90 天的历史样本，这样热力图/月度趋势/最近事件
// 在演示模式下打开就能看到完整效果，而不是一片空白。只在该设备尚无历史数据时写入一次，
// 避免每次重启服务都重复追加。
func (s *Server) seedDemoHistory() {
	now := time.Now()
	seed := func(device string, days int, typAFn, typBFn func(idx int) int) {
		if len(s.hist.Recent(device, 100000*time.Hour)) > 0 {
			return
		}
		for idx := 0; idx < days; idx++ {
			t := now.AddDate(0, 0, -(days - 1 - idx))
			typA := typAFn(idx)
			typB := typBFn(idx)
			worst := typA
			if typB > worst {
				worst = typB
			}
			lvl := "ok"
			preEOL := 1
			switch {
			case worst >= 11:
				lvl = "crit"
				preEOL = 2
			case worst >= 9:
				lvl = "warn"
				preEOL = 2
			case worst == 0:
				lvl = "unknown"
			}
			_ = s.hist.Append(store.Sample{Time: t, Device: device, LifeTimeTypA: typA, LifeTimeTypB: typB, PreEOLInfo: preEOL, Level: lvl})
		}
	}
	// mmcblk0：近 90 天缓慢磨损至 A=3、B=4。
	seed("mmcblk0（演示数据）", 90,
		func(idx int) int { return 2 + idx/55 },
		func(idx int) int { return 2 + idx/40 },
	)
	// mmcblk1：近 90 天 A 升至 9 档、B 加速升至 11 档（超出上限）。
	seed("mmcblk1（演示数据）", 90,
		func(idx int) int { return 2 + idx*7/89 },
		func(idx int) int { return 3 + idx*8/89 },
	)
}

// ---------- 实时写入统计（/proc/diskstats） ----------

// diskIOLoop 周期性采样 /proc/diskstats，计算写入速率/IOPS 增量。无人访问页面时降频至 10 秒，兼顾日写入精确与低功耗。
func (s *Server) diskIOLoop() {
	if s.cfg.Demo {
		return
	}
	s.sampleDiskIO()
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	var lastTick time.Time
	for {
		select {
		case <-s.stopCh:
			return
		case now := <-t.C:
			if s.isIdlePowerSave(60) && !lastTick.IsZero() && now.Sub(lastTick) < 10*time.Second {
				continue
			}
			lastTick = now
			s.sampleDiskIO()
		}
	}
}

func diffUint64(cur, prev uint64) uint64 {
	if cur < prev {
		return 0
	}
	return cur - prev
}

var nvmeWholeDiskRe = regexp.MustCompile(`^nvme\d+n\d+$`)

func (s *Server) sampleDiskIO() {
	raw, err := diskstats.ReadRaw(s.cfg.ProcRoot)
	if err != nil {
		log.Printf("读取 /proc/diskstats 失败：%v", err)
		return
	}

	s.mu.RLock()
	mainDevices := make([]string, 0, len(s.last))
	for _, d := range s.last {
		mainDevices = append(mainDevices, d.Name)
	}
	s.mu.RUnlock()

	now := time.Now()
	s.ioMu.Lock()
	defer s.ioMu.Unlock()

	dtSec := 0.0
	if !s.ioLastAt.IsZero() {
		dtSec = now.Sub(s.ioLastAt).Seconds()
	}

	// 同时把物理整盘（nvme*n* / sd*）也写入 dailyIO 持久化统计，用于硬盘日均写入与 SSD 寿命校准
	for name, cur := range raw {
		isWholePhys := nvmeWholeDiskRe.MatchString(name)
		if !isWholePhys && strings.HasPrefix(name, "sd") && len(name) >= 3 && len(name) <= 4 {
			allLower := true
			for _, r := range name[2:] {
				if r < 'a' || r > 'z' {
					allLower = false
					break
				}
			}
			isWholePhys = allLower
		}

		interested := false
		isMainEMMC := false
		for _, md := range mainDevices {
			if name == md {
				interested = true
				isMainEMMC = true
				break
			}
			if isPartitionOf(name, md) {
				interested = true
				break
			}
		}

		if (isMainEMMC || isWholePhys) && s.dailyIO != nil {
			s.dailyIO.Record(name, cur.SectorsWritten*512, dtSec, now)
		}

		if !interested {
			continue
		}

		if prev, ok := s.ioLastRaw[name]; ok && dtSec > 0 {
			dw := diffUint64(cur.WritesCompleted, prev.WritesCompleted)
			ds := diffUint64(cur.SectorsWritten, prev.SectorsWritten)
			bps := float64(ds*512) / dtSec
			iops := float64(dw) / dtSec
			const maxIOSeries = 360
			pts := s.ioSeries[name]
			if len(pts) < maxIOSeries {
				s.ioSeries[name] = append(pts, ioPoint{Time: now, Bps: bps, Iops: iops})
			} else {
				// 原地前移，固定内存不泄漏旧底层数组
				copy(pts, pts[1:])
				pts[maxIOSeries-1] = ioPoint{Time: now, Bps: bps, Iops: iops}
				s.ioSeries[name] = pts
			}
		}

		// 24 小时累计窗口：固定锚点 cum[0] 不被覆盖，第 2 次采样即产出实时增量；
		// 之后按 1 分钟粒度封存历史桶（最多 ~1,442 点，省 30 倍内存）并原地前移裁剪。
		curBytes := cur.SectorsWritten * 512
		cum := s.ioCum[name]
		if len(cum) > 0 && curBytes < cum[len(cum)-1].Bytes {
			// 宿主机重启导致内核块设备写入计数器归零，重置累计窗口避免减法下溢
			cum = cum[:0]
		}
		switch {
		case len(cum) == 0:
			cum = append(cum, cumPoint{Time: now, Bytes: curBytes})
		case len(cum) == 1:
			cum = append(cum, cumPoint{Time: now, Bytes: curBytes})
		case now.Sub(cum[len(cum)-2].Time) >= time.Minute:
			cum = append(cum, cumPoint{Time: now, Bytes: curBytes})
		default:
			cum[len(cum)-1] = cumPoint{Time: now, Bytes: curBytes}
		}
		cutoff := now.Add(-24 * time.Hour)
		drop := 0
		for drop < len(cum)-1 && cum[drop].Time.Before(cutoff) {
			drop++
		}
		if drop > 0 {
			kept := copy(cum, cum[drop:])
			cum = cum[:kept]
		}
		s.ioCum[name] = cum

		s.ioLastRaw[name] = cur
	}
	s.ioLastAt = now
}

type diskIOPoint struct {
	Time time.Time `json:"t"`
	Bps  float64   `json:"bps"`
	Iops float64   `json:"iops"`
}

type diskIODevice struct {
	Device              string        `json:"device"`
	Label               string        `json:"label"`
	Kind                string        `json:"kind"`
	MountPoint          string        `json:"mount_point,omitempty"`
	WriteBps            float64       `json:"write_bytes_per_sec"`
	IOPS                float64       `json:"iops"`
	Write24hMiB         float64       `json:"write_mib_24h"`
	SampleWindowSeconds float64       `json:"sample_window_seconds"`
	DWPD24h             *float64      `json:"dwpd_24h,omitempty"`
	DWPDExtrapolated    bool          `json:"dwpd_extrapolated,omitempty"`
	StableDailyBytes    float64       `json:"stable_daily_bytes,omitempty"`
	AvgDailyBytes7d     float64       `json:"avg_daily_bytes_7d,omitempty"`
	AvgDailyBytes30d    float64       `json:"avg_daily_bytes_30d,omitempty"`
	TodayWrittenBytes   uint64        `json:"today_written_bytes,omitempty"`
	TrackedDays         int           `json:"tracked_days,omitempty"`
	TrackedSeconds      int64         `json:"tracked_seconds,omitempty"`
	Confidence          string        `json:"confidence,omitempty"`
	ConfidenceLabel     string        `json:"confidence_label,omitempty"`
	BasisLabel          string        `json:"basis_label,omitempty"`
	CalibratedTierBytes float64       `json:"calibrated_tier_bytes,omitempty"`
	CalibratedNote      string        `json:"calibrated_note,omitempty"`
	Series              []diskIOPoint `json:"series"`
}

func labelFor(name, main string) string {
	if name == main {
		return "整盘 " + name
	}
	return "分区 " + name
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (s *Server) handleDiskIO(w http.ResponseWriter, r *http.Request) {
	s.markWebActivity()
	if s.cfg.Demo {
		writeJSON(w, http.StatusOK, s.demoDiskIO())
		return
	}

	mounts := iotop.ResolveMounts(s.cfg.ProcRoot)

	s.mu.RLock()
	mainDevices := make([]string, 0, len(s.last))
	capacity := map[string]int64{}
	for _, d := range s.last {
		mainDevices = append(mainDevices, d.Name)
		capacity[d.Name] = d.SizeBytes
	}
	s.mu.RUnlock()

	s.ioMu.Lock()
	defer s.ioMu.Unlock()

	devices := make([]diskIODevice, 0)
	for _, main := range mainDevices {
		parts := make([]string, 0)
		for name := range s.ioSeries {
			if isPartitionOf(name, main) && !containsStr(parts, name) {
				parts = append(parts, name)
			}
		}
		for name := range s.ioCum {
			if isPartitionOf(name, main) && !containsStr(parts, name) {
				parts = append(parts, name)
			}
		}
		sort.Strings(parts)
		names := append([]string{main}, parts...)

		for _, name := range names {
			kind := "partition"
			if name == main {
				kind = "disk"
			}

			var lastBps, lastIops float64
			series := make([]diskIOPoint, 0)
			if pts := s.ioSeries[name]; len(pts) > 0 {
				last := pts[len(pts)-1]
				lastBps, lastIops = last.Bps, last.Iops
				start := 0
				if len(pts) > 120 {
					start = len(pts) - 120
				}
				for _, p := range pts[start:] {
					series = append(series, diskIOPoint{Time: p.Time, Bps: p.Bps, Iops: p.Iops})
				}
			}

			var deltaBytes uint64
			var winSec float64
			if cum := s.ioCum[name]; len(cum) >= 2 {
				deltaBytes = diffUint64(cum[len(cum)-1].Bytes, cum[0].Bytes)
				winSec = cum[len(cum)-1].Time.Sub(cum[0].Time).Seconds()
			}

			dev := diskIODevice{
				Device: name, Label: labelFor(name, main), Kind: kind, MountPoint: mounts[name],
				WriteBps: lastBps, IOPS: lastIops,
				Write24hMiB: float64(deltaBytes) / (1024 * 1024), SampleWindowSeconds: winSec, Series: series,
			}
			if kind == "disk" {
				var sum store.DailyIOSummary
				if s.dailyIO != nil {
					sum = s.dailyIO.Summary(main, 30, s.hist, capacity[main])
					dev.StableDailyBytes = sum.StableDailyBytes
					dev.AvgDailyBytes7d = sum.AvgDailyBytes7d
					dev.AvgDailyBytes30d = sum.AvgDailyBytes30d
					dev.TodayWrittenBytes = sum.TodayWrittenBytes
					dev.TrackedDays = sum.TrackedDays
					dev.TrackedSeconds = sum.TrackedSeconds
					dev.Confidence = sum.Confidence
					dev.ConfidenceLabel = sum.ConfidenceLabel
					dev.BasisLabel = sum.BasisLabel
					dev.CalibratedTierBytes = sum.CalibratedTierBytes
					dev.CalibratedNote = sum.CalibratedNote
					// 容器刚升级重启时，若持久化当日写入量大于刚重开的内存窗口，接续当日累计不回零
					if sum.TodayWrittenBytes > deltaBytes {
						deltaBytes = sum.TodayWrittenBytes
						dev.Write24hMiB = float64(deltaBytes) / (1024 * 1024)
					}
					if float64(sum.TodayTrackedSeconds) > winSec {
						winSec = float64(sum.TodayTrackedSeconds)
						dev.SampleWindowSeconds = winSec
					}
				}
				if capVal := capacity[main]; capVal > 0 {
					var dailyForDWPD float64
					if winSec >= 20*3600 {
						dailyForDWPD = float64(deltaBytes)
					} else if sum.StableDailyBytes > 0 {
						dailyForDWPD = sum.StableDailyBytes
						dev.DWPDExtrapolated = true
					} else if winSec >= 2 && deltaBytes > 0 {
						dailyForDWPD = float64(deltaBytes) * (86400.0 / winSec)
						dev.DWPDExtrapolated = true
					}
					dwpd := dailyForDWPD / float64(capVal)
					dev.DWPD24h = &dwpd
				}
			}
			devices = append(devices, dev)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"generated_at": time.Now(), "devices": devices})
}

// demoDiskIO 为演示模式即时生成一组看起来会"实时波动"的虚构写入数据，同时附上挂载点与长期稳定日均写入统计。
func (s *Server) demoDiskIO() map[string]any {
	now := time.Now()
	demoMounts := iotop.DemoSnapshot().Mounts
	mkSeries := func(baseBps, baseIops, amp, shift float64, n int) []diskIOPoint {
		pts := make([]diskIOPoint, 0, n)
		for i := n - 1; i >= 0; i-- {
			t := now.Add(-time.Duration(i*2) * time.Second)
			phase := float64(t.Unix())/11.0 + shift
			wave := 0.55*math.Sin(phase) + 0.30*math.Cos(phase*2.3+shift) + 0.15*math.Sin(phase*5.1)
			bps := baseBps + amp*wave
			if bps < 0 {
				bps = 0
			}
			iopsWave := 0.55*math.Sin(phase+0.8) + 0.30*math.Cos(phase*2.7) + 0.15*math.Sin(phase*4.3)
			iops := baseIops + (baseIops*0.42)*iopsWave
			if iops < 0 {
				iops = 0
			}
			pts = append(pts, diskIOPoint{Time: t, Bps: bps, Iops: iops})
		}
		return pts
	}

	mk := func(device, label, kind string, baseBps, baseIops, amp, shift, write24h, capBytes float64, withDwpd bool) diskIODevice {
		d := diskIODevice{
			Device: device, Label: label, Kind: kind, MountPoint: demoMounts[device],
			Series: mkSeries(baseBps, baseIops, amp, shift, 120), Write24hMiB: write24h, SampleWindowSeconds: 86400,
		}
		if len(d.Series) > 0 {
			last := d.Series[len(d.Series)-1]
			d.WriteBps, d.IOPS = last.Bps, last.Iops
		}
		if withDwpd && capBytes > 0 {
			dwpd := write24h * 1024 * 1024 / capBytes
			d.DWPD24h = &dwpd
		}
		if kind == "disk" && s.dailyIO != nil {
			sum := s.dailyIO.Summary(device, 30, s.hist, int64(capBytes))
			d.StableDailyBytes = sum.StableDailyBytes
			d.AvgDailyBytes7d = sum.AvgDailyBytes7d
			d.AvgDailyBytes30d = sum.AvgDailyBytes30d
			d.TodayWrittenBytes = sum.TodayWrittenBytes
			d.TrackedDays = sum.TrackedDays
			d.TrackedSeconds = sum.TrackedSeconds
			d.Confidence = sum.Confidence
			d.ConfidenceLabel = sum.ConfidenceLabel
			d.BasisLabel = sum.BasisLabel
			d.CalibratedTierBytes = sum.CalibratedTierBytes
			d.CalibratedNote = sum.CalibratedNote
		}
		return d
	}

	devices := []diskIODevice{
		mk("mmcblk0（演示数据）", "整盘 mmcblk0（演示数据）", "disk", 24800, 2.6, 8600, 0.0, 1780.0, 32*1e9, true),
		mk("mmcblk0p1（演示数据）", "分区 mmcblk0p1（演示数据）", "partition", 0, 0.0, 0, 0.4, 0.0, 32*1e9, false),
		mk("mmcblk0p2（演示数据）", "分区 mmcblk0p2（演示数据）", "partition", 0, 0.0, 0, 0.8, 0.0, 32*1e9, false),
		mk("mmcblk0p3（演示数据）", "分区 mmcblk0p3（演示数据）", "partition", 2100, 0.4, 950, 1.3, 126.0, 32*1e9, false),
		mk("mmcblk0p4（演示数据）", "分区 mmcblk0p4（演示数据）", "partition", 9400, 1.2, 4100, 2.1, 610.0, 32*1e9, false),
		mk("mmcblk0p5（演示数据）", "分区 mmcblk0p5（演示数据）", "partition", 13300, 1.0, 4800, 3.4, 1044.0, 32*1e9, false),
		mk("mmcblk0p6（演示数据）", "分区 mmcblk0p6（演示数据）", "partition", 0, 0.0, 0, 4.0, 0.0, 32*1e9, false),
		mk("mmcblk1（演示数据）", "整盘 mmcblk1（演示数据）", "disk", 680000, 28.4, 240000, 0.5, 6144.0, 16*1e9, true),
		mk("mmcblk1p1（演示数据）", "分区 mmcblk1p1（演示数据）", "partition", 180000, 7.2, 65000, 1.7, 1520.0, 16*1e9, false),
		mk("mmcblk1p2（演示数据）", "分区 mmcblk1p2（演示数据）", "partition", 420000, 18.0, 155000, 2.9, 3920.0, 16*1e9, false),
		mk("mmcblk1p3（演示数据）", "分区 mmcblk1p3（演示数据）", "partition", 80000, 3.2, 32000, 4.1, 704.0, 16*1e9, false),
	}
	return map[string]any{"generated_at": now, "devices": devices}
}

// EmbeddedWebFS 由 cmd/emmcguard 包传入真正的 embed.FS；这里只是类型别名方便引用。
var _ = embed.FS{}
