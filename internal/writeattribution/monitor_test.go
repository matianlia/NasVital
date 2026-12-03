package writeattribution

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReconcileWithoutNettingOppositeGaps(t *testing.T) {
	dir := t.TempDir()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := &Monitor{device: "nvme0n1"}
	now := time.Now()
	for i, v := range []struct{ sectors, group uint64 }{
		{100, 10000}, {110, 13072}, {112, 15120},
	} {
		m.record(sample{
			at: now.Add(time.Duration(i) * time.Minute), id: "259:0:1",
			sectors: v.sectors, groupsOK: true, processOK: true,
			groups: map[string]groupCounter{"/writer": {label: "writer", bytes: v.group, file: info}},
		}, []candidate{{key: "file-writer", name: "app", estimated: 1024,
			files: []fileHint{{Path: "/data/a", Verified: true}}}}, "")
	}
	got := m.snapshot(now.Add(2*time.Minute), true)
	if got.DeviceBytes != 6144 || got.AttributedBytes != 5120 ||
		got.UnattributedBytes != 2048 || got.ExcessBytes != 1024 {
		t.Fatalf("wrong reconciliation: %+v", got)
	}
	if got.DeviceSeconds != 120 || got.CgroupSeconds != 120 || got.ProcessSeconds != 120 ||
		len(got.GroupWriters) != 1 || len(got.ProcessWriters) != 1 ||
		got.ProcessWriters[0].Bytes != 2048 || len(got.ProcessWriters[0].Files) != 1 {
		t.Fatalf("wrong coverage or ranking: %+v", got)
	}
	if hidden := m.snapshot(now.Add(2*time.Minute), false); hidden.ProcessSeconds != 0 || len(hidden.ProcessWriters) != 0 {
		t.Fatalf("process monitoring turned off: %+v", hidden)
	}
	got = m.snapshot(now.Add(24*time.Hour+time.Second), true)
	if got.DeviceBytes != 1024 || got.DeviceSeconds != 60 || len(got.ProcessWriters[0].Files) != 0 {
		t.Fatalf("expired interval or files remained: %+v", got)
	}
}

func TestResetAndSamplingGap(t *testing.T) {
	m := &Monitor{device: "nvme0n1"}
	now := time.Now()
	for _, v := range []struct {
		minutes int
		id      string
		sectors uint64
	}{
		{0, "old", 200}, {1, "old", 202}, {2, "old", 1},
		{3, "", 0}, {4, "old", 4}, {8, "old", 9},
		{9, "old", 10},
	} {
		m.record(sample{at: now.Add(time.Duration(v.minutes) * time.Minute), id: v.id, sectors: v.sectors}, nil, "")
	}
	got := m.snapshot(now.Add(9*time.Minute), true)
	if got.DeviceBytes != 1536 || got.UnattributedBytes != 1536 || got.DeviceSeconds != 120 || got.CgroupSeconds != 0 {
		t.Fatalf("counter reset, missing device or gap counted: %+v", got)
	}
	m.record(sample{at: now.Add(10 * time.Minute), id: "new", sectors: 21}, nil, "")
	got = m.snapshot(now.Add(10*time.Minute), true)
	if got.Available || got.DeviceBytes != 0 {
		t.Fatalf("old device history remained: %+v", got)
	}
}

func TestLatestPhysicalDeviceWriteRate(t *testing.T) {
	m := &Monitor{device: "nvme0n1"}
	start := time.Now().Truncate(time.Minute)
	for i, sectors := range []uint64{1000, 1080, 1100} {
		m.record(sample{at: start.Add(time.Duration(i) * 5 * time.Second), id: "disk", sectors: sectors}, nil, "")
	}
	now := start.Add(10 * time.Second)
	got := m.snapshot(now, false)
	recent := got.RecentDeviceWrite
	if got.DeviceBytes != 51200 || recent == nil || recent.Bytes != 10240 || recent.BPS != 2048 ||
		recent.Seconds != 5 || !recent.From.Equal(start.Add(5*time.Second)) || !recent.To.Equal(now) {
		t.Fatalf("unexpected latest physical rate: %+v; total %d", recent, got.DeviceBytes)
	}
	if got := m.snapshot(now.Add(maxInterval+time.Second), false); got.RecentDeviceWrite != nil {
		t.Fatal("stale device rate is still present")
	}
	m.record(sample{at: now.Add(5 * time.Second), id: "disk", sectors: 1100}, nil, "")
	if recent := m.snapshot(now.Add(5*time.Second), false).RecentDeviceWrite; recent == nil || recent.BPS != 0 {
		t.Fatalf("valid zero rate should remain present: %+v", recent)
	}
	m.record(sample{at: now.Add(10 * time.Second), id: "new-disk", sectors: 10}, nil, "")
	if got := m.snapshot(now.Add(10*time.Second), false); got.RecentDeviceWrite != nil {
		t.Fatal("a physical device replacement must clear the rate")
	}
}

func TestFastSamplesKeepCoverageAndBothReconciliationGaps(t *testing.T) {
	now := time.Now().Truncate(time.Minute)
	info, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := &Monitor{device: "nvme0n1"}
	for i, v := range []struct{ sectors, group uint64 }{
		{100, 10_000}, {110, 13_072}, {112, 15_120},
	} {
		m.record(sample{
			at: now.Add(time.Duration(i) * 5 * time.Second), id: "259:0:1",
			sectors: v.sectors, groupsOK: true,
			groups: map[string]groupCounter{"/cron": {label: "cron.service", bytes: v.group, file: info}},
		}, nil, "")
	}
	got := m.snapshot(now.Add(10*time.Second), false)
	if len(m.history) != 1 || got.DeviceSeconds != 10 || got.DeviceBytes != 6144 ||
		got.AttributedBytes != 5120 || got.UnattributedBytes != 2048 || got.ExcessBytes != 1024 {
		t.Fatalf("incorrect live sampling totals: %+v", got)
	}
	if len(got.GroupWriters) != 1 || got.GroupWriters[0].Bytes != 5120 {
		t.Fatalf("incomplete per-service totals: %+v", got.GroupWriters)
	}
}

func TestCollectOnePhysicalDisk(t *testing.T) {
	root := t.TempDir()
	proc, sys := filepath.Join(root, "proc"), filepath.Join(root, "sys")
	disk := filepath.Join(sys, "block", "nvme0n1")
	group := filepath.Join(proc, "1", "root", "sys", "fs", "cgroup")
	scope := "system.slice/docker-0123456789abcdef.scope"
	put(t, disk, "dev", "259:0")
	put(t, disk, "queue/rotational", "0")
	put(t, disk, "device/uevent", "")
	put(t, group, "cgroup.controllers", "cpu io memory")
	put(t, group, "io.stat", "259:0 wbytes=60000")
	put(t, group, "system.slice/io.stat", "259:0 wbytes=20000")
	put(t, group, scope+"/io.stat", "259:0 wbytes=18000")
	put(t, group, scope+"/worker/io.stat", "259:0 wbytes=18000")
	put(t, proc, "diskstats", "259 0 nvme0n1 0 0 0 0 0 0 100\n8 0 sda 0 0 0 0 0 0 100\n")
	m, err := New(proc, sys, "/dev/nvme0n1", "")
	if err != nil {
		t.Fatal(err)
	}
	m.Sample(false)
	put(t, proc, "diskstats", "259 0 nvme0n1 0 0 0 0 0 0 120\n8 0 sda 0 0 0 0 0 0 100000\n")
	put(t, group, scope+"/io.stat", "259:0 wbytes=23120\n8:0 wbytes=9000")
	put(t, group, scope+"/worker/io.stat", "259:0 wbytes=23120")
	m.Sample(false)
	got := m.Snapshot(false)
	if got.DeviceBytes != 10240 || got.AttributedBytes != 5120 || got.UnattributedBytes != 5120 ||
		len(got.GroupWriters) != 1 || got.GroupWriters[0].Name != "容器 0123456789ab" {
		t.Fatalf("wrong device or duplicate group data: %+v", got)
	}
	if _, err := New(proc, sys, "nvme0n1p1", ""); err == nil {
		t.Fatal("selected a partition as a physical device")
	}
}

func TestPathHintsFollowContainerBindMount(t *testing.T) {
	host := parseMounts(strings.NewReader("17 1 8:2 / / rw - ext4 /dev/sda2 rw\n" +
		"22 17 0:39 / /mnt/pool rw - zfs pool/root rw\n" +
		"23 22 0:40 / /mnt/pool/apps rw - zfs pool/apps rw\n"))
	hints := resolveHints(host, "/mnt/pool")
	container := parseMounts(strings.NewReader(
		"31 1 0:40 /vm\\040data /vol rw - zfs pool/apps rw\n" +
			"32 1 0:41 / /other rw - zfs other/apps rw\n"))
	if len(hints) != 2 || !hints[0].matches(container["31"], "/vol/image") ||
		hints[0].matches(container["31"], "/volume/image") ||
		hints[0].matches(container["32"], "/other/image") {
		t.Fatalf("bad host-to-container mapping: %+v", hints)
	}
	id, writable, known := descriptor(strings.NewReader("flags:\t0100002\nmnt_id:\t31\n"))
	if id != "31" || !writable || !known {
		t.Fatalf("unexpected descriptor: %q %v %v", id, writable, known)
	}
}

func TestProcessEstimateUsesStablePIDAndDirectMounts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux /proc link fixture")
	}
	root := t.TempDir()
	pidDir := filepath.Join(root, "19")
	put(t, pidDir, "comm", "vm-worker")
	put(t, pidDir, "stat", "19 (worker ) vm) S "+strings.Repeat("0 ", 18)+"123")
	put(t, pidDir, "cgroup", "0::/docker/0123456789abcdef")
	put(t, pidDir, "mountinfo", "30 1 259:1 / /vm rw - ext4 /dev/nvme0n1p1 rw\n")
	put(t, pidDir, "fdinfo/3", "flags:\t02\nmnt_id:\t30\n")
	target := "/vm/image.qcow2"
	if err := os.MkdirAll(filepath.Join(pidDir, "fd"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(pidDir, "fd", "3")); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{"259:1": true}
	ioStat := func(total, cancelled int) {
		put(t, pidDir, "io", fmt.Sprintf("write_bytes: %d\ncancelled_write_bytes: %d", total, cancelled))
	}
	ioStat(100, 0)
	t0, _, _ := readProcesses(root, nil, ids, nil)
	ioStat(1124, 5)
	t1, rows, _ := readProcesses(root, t0, ids, nil)
	if len(rows) != 1 || rows[0].estimated != 0 || len(rows[0].files) != 1 || !rows[0].files[0].Verified {
		t.Fatalf("expected only a direct file clue on first observed write: %+v", rows)
	}
	ioStat(2148, 29)
	t2, rows, _ := readProcesses(root, t1, ids, nil)
	if len(rows) != 1 || rows[0].estimated != 1000 {
		t.Fatalf("expected a net process estimate: %+v", rows)
	}
	put(t, pidDir, "stat", "19 (replacement) S "+strings.Repeat("0 ", 18)+"456")
	ioStat(4000, 30)
	_, rows, _ = readProcesses(root, t2, ids, nil)
	if len(rows) != 0 {
		t.Fatalf("PID reuse generated a delta: %+v", rows)
	}
}

func put(t *testing.T, root, file, contents string) {
	t.Helper()
	name := filepath.Join(root, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
}
