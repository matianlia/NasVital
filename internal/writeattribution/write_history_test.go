package writeattribution

import (
	"os"
	"testing"
	"time"
)

func TestWriteHistoryRanksAllServicesOnTheSameDevice(t *testing.T) {
	info, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().Truncate(writeWindowWidth)
	m := &Monitor{device: "nvme0n1"}
	for _, point := range []struct {
		seconds                    int
		sectors, cron, docker, nas uint64
	}{
		{290, 1000, 50000, 7000, 30000},
		{300, 1008, 53072, 7000, 30512},
		{310, 1048, 57168, 19288, 31024},
		{320, 1052, 57168, 19288, 32048},
	} {
		m.record(sample{
			at: base.Add(time.Duration(point.seconds) * time.Second), id: "259:0:1", sectors: point.sectors, groupsOK: true,
			groups: map[string]groupCounter{
				"/cron":   {label: "cron.service", bytes: point.cron, file: info},
				"/reader": {label: "容器 123456789abc", dockerName: "reader", dockerID: "123456789abc", bytes: point.docker, file: info},
				"/nas":    {label: "nas-service.service", bytes: point.nas, file: info},
			},
		}, nil, "")
	}
	now := base.Add(320 * time.Second)
	recent := m.snapshot(now, false).RecentDeviceWrite
	if recent == nil || len(recent.Writers) != 1 || recent.Writers[0].Name != "nas-service.service" || recent.Writers[0].Bytes != 1024 {
		t.Fatalf("current ranking is from another sample: %+v", recent)
	}
	m.cronTrace.record(base.Add(315*time.Second), CronTraceRow{Process: "file_search_server", Path: "/index/root.bolt", Bytes: 2048}, 0)
	peak := m.History(now, time.Time{}, true)
	if len(peak.Windows) != 2 || peak.Selected == nil || !peak.Selected.Start.Equal(base.Add(writeWindowWidth)) ||
		peak.Selected.DeviceBytes != 22528 || peak.Selected.UnattributedBytes != 4608 || peak.Selected.AttributedBytes != 17920 || peak.Selected.SampledSeconds != 20 {
		t.Fatalf("incorrect peak window: %+v", peak.Selected)
	}
	if len(peak.Writers) != 3 || peak.Writers[0].Name != "reader" || peak.Writers[0].Bytes != 12288 ||
		peak.Writers[1].Name != "cron.service" || peak.Trace == nil || len(peak.Trace.Processes) != 1 || peak.Trace.Processes[0].UnknownBytes != 2048 {
		t.Fatalf("missing device writers or separate process clues: %+v", peak)
	}
	old := m.History(now, base, true)
	if old.Selected.DeviceBytes != 4096 || old.Selected.SampledSeconds != 10 || len(old.Writers) != 2 || old.Writers[0].Name != "cron.service" || old.Trace.Bytes != 0 {
		t.Fatalf("incorrect results on window boundary: %+v", old)
	}
}
