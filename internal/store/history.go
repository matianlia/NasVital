// Package store 负责把每次扫描到的 eMMC 健康快照落盘，保留历史趋势，
// 这样前端才能画出"寿命档位随时间变化"的曲线，而不只是看到当前这一个数字。
package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Sample 是某一时刻、某个设备的一条健康快照，字段故意保持扁平，方便直接写 JSON Lines。
type Sample struct {
	Time         time.Time `json:"time"`
	Device       string    `json:"device"`
	LifeTimeTypA int       `json:"life_time_typ_a"`
	LifeTimeTypB int       `json:"life_time_typ_b"`
	PreEOLInfo   int       `json:"pre_eol_info"`
	UsedPercent  *int      `json:"used_percent,omitempty"`
	Level        string    `json:"level"`
}

// History 管理落盘文件的读写，内存里保留最近一段时间的样本用于快速查询。
type History struct {
	mu       sync.Mutex
	path     string
	retain   time.Duration
	minGap   time.Duration // 同一设备两次落盘之间的最小间隔，避免文件被刷爆
	cache    map[string][]Sample // device -> 按时间升序的样本
	lastSeen map[string]time.Time
}

// Open 打开（或创建）位于 dataDir 下的历史记录文件。
// retain 是保留多久的历史（例如 90 天），minGap 是同一设备两次落盘的最小间隔（例如 1 小时），
// 用来防止"每几秒扫描一次"把文件写成几十万行——寿命档位本身变化很慢，不需要那么密的采样密度。
func Open(dataDir string, retain, minGap time.Duration) (*History, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录 %s 失败：%w", dataDir, err)
	}
	h := &History{
		path:     filepath.Join(dataDir, "history.jsonl"),
		retain:   retain,
		minGap:   minGap,
		cache:    make(map[string][]Sample),
		lastSeen: make(map[string]time.Time),
	}
	if err := h.load(); err != nil {
		return nil, err
	}
	return h, nil
}

func (h *History) load() error {
	f, err := os.Open(h.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("读取历史文件 %s 失败：%w", h.path, err)
	}
	defer f.Close()

	cutoff := time.Now().Add(-h.retain)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var s Sample
		if err := json.Unmarshal(line, &s); err != nil {
			continue // 容忍历史文件里偶尔出现的坏行，不因此拒绝启动
		}
		if s.Time.Before(cutoff) {
			continue
		}
		h.cache[s.Device] = append(h.cache[s.Device], s)
		if h.lastSeen[s.Device].IsZero() || s.Time.After(h.lastSeen[s.Device]) {
			h.lastSeen[s.Device] = s.Time
		}
	}
	for dev := range h.cache {
		sort.Slice(h.cache[dev], func(i, j int) bool { return h.cache[dev][i].Time.Before(h.cache[dev][j].Time) })
	}
	return sc.Err()
}

// Append 记录一条新样本；如果距离该设备上一条样本的时间差小于 minGap，则跳过（但仍会与内存比较，确保不漏掉等级变化）。
// 等级发生变化（比如从 ok 变成 warn）时，无论间隔多短都会强制记录，这样"刚好劣化"的时刻不会被采样间隔盖掉。
func (h *History) Append(s Sample) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	last, ok := h.lastRecord(s.Device)
	if ok {
		sameLevel := last.Level == s.Level
		sameUsed := (last.UsedPercent == nil && s.UsedPercent == nil) ||
			(last.UsedPercent != nil && s.UsedPercent != nil && *last.UsedPercent == *s.UsedPercent)
		tooSoon := s.Time.Sub(last.Time) < h.minGap
		if sameLevel && sameUsed && tooSoon {
			return nil
		}
	}

	f, err := os.OpenFile(h.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("打开历史文件 %s 失败：%w", h.path, err)
	}
	defer f.Close()

	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		return fmt.Errorf("写入历史文件失败：%w", err)
	}

	h.cache[s.Device] = append(h.cache[s.Device], s)
	h.lastSeen[s.Device] = s.Time
	return nil
}

func (h *History) lastRecord(device string) (Sample, bool) {
	arr := h.cache[device]
	if len(arr) == 0 {
		return Sample{}, false
	}
	return arr[len(arr)-1], true
}

// Recent 返回某个设备最近 window 时长内的样本（按时间升序），用于前端画趋势图。
func (h *History) Recent(device string, window time.Duration) []Sample {
	h.mu.Lock()
	defer h.mu.Unlock()

	cutoff := time.Now().Add(-window)
	arr := h.cache[device]
	out := make([]Sample, 0, len(arr))
	for _, s := range arr {
		if s.Time.After(cutoff) {
			out = append(out, s)
		}
	}
	return out
}

// SetRetain 动态更新历史样本保留时长（用于页面设置实时生效）。
func (h *History) SetRetain(retain time.Duration) {
	if retain <= 0 {
		return
	}
	h.mu.Lock()
	h.retain = retain
	h.mu.Unlock()
}

// Prune 清理内存与文件中早于 retain 期限的样本；建议每天调用一次，避免文件无限增长。
func (h *History) Prune() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	cutoff := time.Now().Add(-h.retain)
	tmpPath := h.path + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("创建临时文件失败：%w", err)
	}

	for dev, arr := range h.cache {
		kept := arr[:0:0]
		for _, s := range arr {
			if s.Time.Before(cutoff) {
				continue
			}
			kept = append(kept, s)
			b, err := json.Marshal(s)
			if err != nil {
				continue
			}
			if _, err := f.Write(append(b, '\n')); err != nil {
				f.Close()
				os.Remove(tmpPath)
				return fmt.Errorf("写入临时文件失败：%w", err)
			}
		}
		h.cache[dev] = kept
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, h.path)
}

// DailyStat 是按天聚合后的一条记录，用于前端渲染近 90 天的状态热力图。
// Level 为空表示这一天没有落盘数据（容器可能当天未运行）。
type DailyStat struct {
	Date         string `json:"date"`
	Level        string `json:"level,omitempty"`
	LifeTimeTypA int    `json:"life_time_typ_a"`
	UsedPercent  *int   `json:"used_percent,omitempty"`
}

// MonthlyStat 是按月聚合后的一条记录，用于前端渲染近 12 个月的寿命档位趋势。
type MonthlyStat struct {
	Month        string `json:"month"`
	Level        string `json:"level,omitempty"`
	LifeTimeTypA int    `json:"life_time_typ_a"`
	UsedPercent  *int   `json:"used_percent,omitempty"`
}

func levelRank(l string) int {
	switch l {
	case "crit":
		return 3
	case "warn":
		return 2
	case "ok":
		return 1
	default:
		return 0
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// DailyStats 按天聚合最近 days 天的样本：每天取当天出现过的最差等级，
// 以及该天最后一条样本的寿命档位值（life_time 的 A/B 两个字段取较差者）。
// 没有样本的那天仍会在结果里占一个空位（Level 为空），方便前端画出连续的热力图网格。
func (h *History) DailyStats(device string, days int) []DailyStat {
	h.mu.Lock()
	defer h.mu.Unlock()

	cutoff := time.Now().AddDate(0, 0, -days)
	worstByDate := map[string]string{}
	typByDate := map[string]int{}
	usedByDate := map[string]int{}
	for _, s := range h.cache[device] {
		if s.Time.Before(cutoff) {
			continue
		}
		d := s.Time.Local().Format("2006-01-02")
		if cur, ok := worstByDate[d]; !ok || levelRank(s.Level) > levelRank(cur) {
			worstByDate[d] = s.Level
		}
		typByDate[d] = maxInt(s.LifeTimeTypA, s.LifeTimeTypB)
		if s.UsedPercent != nil {
			if cur, ok := usedByDate[d]; !ok || *s.UsedPercent > cur {
				usedByDate[d] = *s.UsedPercent
			}
		}
	}

	out := make([]DailyStat, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Local().Format("2006-01-02")
		ds := DailyStat{Date: d}
		if lvl, ok := worstByDate[d]; ok {
			ds.Level = lvl
			ds.LifeTimeTypA = typByDate[d]
			if u, hasU := usedByDate[d]; hasU {
				v := u
				ds.UsedPercent = &v
			}
		}
		out = append(out, ds)
	}
	return out
}

// MonthlyStats 按月聚合最近 months 个月的样本，逻辑与 DailyStats 相同，只是分组粒度换成月份。
// 使用每月 1 号做月份步进，避免 29/30/31 号执行 AddDate(0, -i, 0) 时因月末溢出导致跳月（如跳过 2 月、重复 3 月）。
func (h *History) MonthlyStats(device string, months int) []MonthlyStat {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now().Local()
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	cutoff := firstOfMonth.AddDate(0, -(months - 1), 0)
	worstByMonth := map[string]string{}
	typByMonth := map[string]int{}
	usedByMonth := map[string]int{}
	for _, s := range h.cache[device] {
		if s.Time.Before(cutoff) {
			continue
		}
		m := s.Time.Local().Format("2006-01")
		if cur, ok := worstByMonth[m]; !ok || levelRank(s.Level) > levelRank(cur) {
			worstByMonth[m] = s.Level
		}
		typByMonth[m] = maxInt(s.LifeTimeTypA, s.LifeTimeTypB)
		if s.UsedPercent != nil {
			if cur, ok := usedByMonth[m]; !ok || *s.UsedPercent > cur {
				usedByMonth[m] = *s.UsedPercent
			}
		}
	}

	out := make([]MonthlyStat, 0, months)
	for i := months - 1; i >= 0; i-- {
		m := firstOfMonth.AddDate(0, -i, 0).Format("2006-01")
		ms := MonthlyStat{Month: m}
		if lvl, ok := worstByMonth[m]; ok {
			ms.Level = lvl
			ms.LifeTimeTypA = typByMonth[m]
			if u, hasU := usedByMonth[m]; hasU {
				v := u
				ms.UsedPercent = &v
			}
		}
		out = append(out, ms)
	}
	return out
}

// RecentN 返回某设备最近 limit 条样本，按时间倒序（最新的在前），用于前端"最近事件"列表。
func (h *History) RecentN(device string, limit int) []Sample {
	h.mu.Lock()
	defer h.mu.Unlock()

	arr := h.cache[device]
	n := len(arr)
	if n == 0 {
		return nil
	}
	start := n - limit
	if start < 0 {
		start = 0
	}
	out := make([]Sample, 0, n-start)
	for i := n - 1; i >= start; i-- {
		out = append(out, arr[i])
	}
	return out
}

// RecentAll 返回所有设备合并后最近 limit 条样本，按时间倒序（最新的在前）。
func (h *History) RecentAll(limit int) []Sample {
	h.mu.Lock()
	defer h.mu.Unlock()

	total := 0
	for _, arr := range h.cache {
		total += len(arr)
	}
	if total == 0 || limit <= 0 {
		return nil
	}
	merged := make([]Sample, 0, total)
	for _, arr := range h.cache {
		merged = append(merged, arr...)
	}
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Time.After(merged[j].Time)
	})
	if len(merged) > limit {
		merged = merged[:limit]
	}
	return merged
}
