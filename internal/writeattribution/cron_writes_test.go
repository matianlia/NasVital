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

func TestCronTaskWritesCollectThreadDeltasByJob(t *testing.T) {
	proc, disk := t.TempDir(), t.TempDir()
	now := time.Now().Truncate(time.Minute)
	group := "1/root/sys/fs/cgroup/system.slice/cron.service/cgroup.procs"
	put(t, proc, group, "10\n11\n12\n13\n")
	put(t, proc, "uptime", "100.00 1.00")
	put(t, disk, "dev", "259:0")
	put(t, disk, "diskseq", "1234")
	put(t, disk, "queue/rotational", "0")
	put(t, disk, "device/uevent", "")
	m := &cronWriteMeter{clockHz: 100}
	procStat := func(pid, name, parent, args string, start int) {
		template := "%s (%s) S %s " + strings.Repeat("0 ", 17) + "%d"
		dir := filepath.Join(proc, pid)
		put(t, dir, "stat", fmt.Sprintf(template, pid, name, parent, start))
		put(t, dir, "comm", name)
		put(t, dir, "cmdline", args)
	}
	thread := func(pid, tid string, start, written, cancelled int) {
		dir := filepath.Join(proc, pid, "task", tid)
		put(t, dir, "stat", fmt.Sprintf("%s (job) S 1 "+strings.Repeat("0 ", 17)+"%d", tid, start))
		put(t, dir, "io", fmt.Sprintf("write_bytes: %d\ncancelled_write_bytes: %d", written, cancelled))
	}
	procStat("10", "cron", "1", "/usr/sbin/cron\x00", 300)
	procStat("11", "sh", "10", "/bin/sh\x00-c\x00/opt/jobs/watcher.sh --private args\x00", 400)
	procStat("12", "worker", "11", "/opt/jobs/helper\x00", 500)
	procStat("13", "file_search_ser", "1", "/usr/bin/file_search_ser\x00", 600)
	thread("10", "10", 300, 5000, 0)
	thread("11", "11", 400, 1024, 0)
	thread("12", "12", 500, 1000, 0)
	thread("12", "21", 600, 1048, 0)
	thread("13", "13", 600, 4096, 0)
	if runtime.GOOS != "windows" {
		dir := filepath.Join(proc, "12")
		put(t, dir, "mountinfo", "30 1 259:0 / /vm rw - ext4 /dev/nvme0n1 rw\n")
		put(t, dir, "fdinfo/3", "flags:\t02\nmnt_id:\t30\n")
		if err := os.MkdirAll(filepath.Join(dir, "fd"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("/vm/log", filepath.Join(dir, "fd", "3")); err != nil {
			t.Fatal(err)
		}
	}
	m.sample(proc, disk, now)

	thread("10", "10", 300, 9000, 0)
	thread("12", "12", 500, 3048, 48) // 2000 attributable bytes
	thread("12", "21", 600, 2072, 0)  // another thread, 1024 bytes
	thread("13", "13", 600, 5096, 0)
	procStat("14", "one-shot", "10", "/opt/jobs/one-shot\x00", 10010)
	thread("14", "14", 10010, 800, 0)
	put(t, proc, group, "10\n11\n12\n13\n14\n")
	put(t, proc, "uptime", "101.00 1.00")
	m.sample(proc, disk, now.Add(time.Second))
	got := m.snapshot(now.Add(time.Second))
	if len(got) != 3 || got[0].Name != "watcher.sh" || got[0].Bytes != 3024 ||
		got[1].Name != "file_search_ser" || got[1].Bytes != 1000 || got[1].SSDSampled ||
		got[2].Name != "one-shot" || got[2].Bytes != 800 {
		t.Fatalf("unexpected task attribution: %+v", got)
	}
	if runtime.GOOS != "windows" && (!got[0].SSDSampled || got[0].SSDBytes != 3024) {
		t.Fatalf("verified mount lost its SSD estimate: %+v", got[0])
	}

	// The writer is still part of its original task after getting reparented.
	procStat("12", "worker", "1", "/opt/jobs/helper\x00", 500)
	thread("12", "12", 500, 4048, 48)
	put(t, proc, group, "10\n12\n13\n")
	m.sample(proc, disk, now.Add(2*time.Second))
	got = m.snapshot(now.Add(2 * time.Second))
	if len(got) != 3 || got[0].Name != "watcher.sh" || got[0].Bytes != 4024 {
		t.Fatalf("reparented process attribution changed: %+v", got)
	}
	if got := m.snapshot(now.Add(window + time.Minute)); len(got) != 0 {
		t.Fatalf("expired task history remained: %+v", got)
	}
}

func TestCronThreadCounterResetDoesNotInflateWrites(t *testing.T) {
	old := cronThread{start: 400, bytes: 4000, cancelled: 10}
	for _, current := range []cronThread{
		{start: 400, bytes: 400, cancelled: 10},
		{start: 400, bytes: 6500, cancelled: 0},
		{start: 499, bytes: 6500, cancelled: 0},
	} {
		if _, ok := cronThreadDelta(current, old, 500); ok {
			t.Fatalf("unexpected bytes for reset or unmatched lifetime: %+v", current)
		}
	}
	if bytes, ok := cronThreadDelta(cronThread{start: 501, bytes: 50}, old, 500); !ok || bytes != 50 {
		t.Fatalf("newly observed thread delta %d, available %v", bytes, ok)
	}
}
