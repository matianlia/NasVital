package writeattribution

import (
	"sort"
	"time"
)

const writeWindowWidth = 5 * time.Minute

type WriteWindow struct {
	Start             time.Time `json:"start"`
	End               time.Time `json:"end"`
	SampledSeconds    int       `json:"sampled_seconds"`
	AttributedSeconds int       `json:"attributed_seconds"`
	DeviceBytes       uint64    `json:"device_bytes"`
	AttributedBytes   uint64    `json:"attributed_bytes"`
	UnattributedBytes uint64    `json:"unattributed_bytes"`
	ExcessBytes       uint64    `json:"excess_bytes"`
}

type WriteHistory struct {
	Device   string        `json:"device"`
	Windows  []WriteWindow `json:"windows"`
	Selected *WriteWindow  `json:"selected,omitempty"`
	Writers  []Writer      `json:"writers,omitempty"`
	Trace    *CronTrace    `json:"trace,omitempty"`
}

func writeWindowStart(end time.Time) time.Time {
	// Assign a sampled interval to the window in which it ends. At an exact
	// boundary the interval belongs to the preceding window, like [from, end).
	return end.Add(-time.Nanosecond).Truncate(writeWindowWidth)
}

func topWriters(rows map[string]Writer, limit int) []Writer {
	keys := rank(rows)
	if len(keys) > limit {
		keys = keys[:limit]
	}
	out := make([]Writer, 0, len(keys))
	for _, key := range keys {
		out = append(out, rows[key])
	}
	return out
}

// History uses the same device and reconciliation counters as the live view.
// Only the requested window's rankings are returned with the window index.
func (m *Monitor) History(now time.Time, selected time.Time, includeTrace bool) WriteHistory {
	out := m.diskHistory(now, selected)
	if includeTrace && out.Selected != nil {
		trace := m.cronTrace.snapshotWindow(now, out.Selected.Start)
		out.Trace = &trace
	}
	return out
}

func (m *Monitor) diskHistory(now, selected time.Time) WriteHistory {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := WriteHistory{Device: m.device}
	cutoff := now.Add(-window)
	var last WriteWindow
	var covered, groupCovered time.Duration
	appendWindow := func() {
		if !last.Start.IsZero() {
			last.SampledSeconds = int(covered.Seconds())
			last.AttributedSeconds = int(groupCovered.Seconds())
			out.Windows = append(out.Windows, last)
		}
	}
	for _, entry := range m.history {
		if entry.from.Before(cutoff) {
			continue
		}
		start := writeWindowStart(entry.to)
		if !start.Equal(last.Start) {
			appendWindow()
			last = WriteWindow{Start: start, End: start.Add(writeWindowWidth)}
			covered, groupCovered = 0, 0
		}
		d := entry.to.Sub(entry.from)
		covered += d
		if entry.cgroupOK {
			groupCovered += d
		}
		last.DeviceBytes += entry.device
		last.AttributedBytes += entry.attributed
		last.UnattributedBytes += entry.gap
		last.ExcessBytes += entry.excess
	}
	appendWindow()
	if len(out.Windows) == 0 {
		return out
	}

	index := -1
	for i := range out.Windows {
		if out.Windows[i].Start.Equal(selected) {
			index = i
			break
		}
	}
	if index < 0 {
		index = len(out.Windows) - 1
		for i := range out.Windows {
			if out.Windows[i].DeviceBytes > out.Windows[index].DeviceBytes {
				index = i
			}
		}
	}
	picked := out.Windows[index]
	out.Selected = &picked
	groups := make(map[string]Writer)
	for _, entry := range m.history {
		if !entry.from.Before(cutoff) && writeWindowStart(entry.to).Equal(picked.Start) {
			accumulate(groups, entry.groups)
		}
	}
	out.Writers = topWriters(groups, detailLimit)
	sort.Slice(out.Windows, func(i, j int) bool { return out.Windows[i].Start.After(out.Windows[j].Start) })
	return out
}
