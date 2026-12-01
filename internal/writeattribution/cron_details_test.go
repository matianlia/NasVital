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

func TestCronTaskDetailsUseOnlyObservedCronProcesses(t *testing.T) {
	proc, sys := t.TempDir(), t.TempDir()
	m, err := New(proc, sys, "nvme0n1", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.CronTaskDetails("../etc"); ok {
		t.Fatal("arbitrary path accepted as a task")
	}
	dir := filepath.Join(proc, "50")
	put(t, proc, "1/comm", "systemd")
	stat := func(start string) {
		put(t, dir, "stat", "50 (file_search_ser) S 1 "+strings.Repeat("0 ", 17)+start)
	}
	stat("400")
	put(t, dir, "cmdline", "/opt/nas/file_search_server\x00--secret\x00private-value\x00")
	put(t, dir, "cgroup", "0::/system.slice/cron.service")
	now := time.Now()
	m.cronWrites.processes = map[string]cronIdentity{
		"50": {start: "400", name: "file_search_server", lastWrite: now, writeBytes: 4096},
	}
	got, ok := m.CronTaskDetails("file_search_server")
	if !ok || len(got.Processes) != 1 {
		t.Fatalf("observed Cron process not included: %+v", got)
	}
	p := got.Processes[0]
	if p.TaskPath != "/opt/nas/file_search_server" || p.Cgroup != "/system.slice/cron.service" ||
		p.Parent != "systemd" || p.LastWrite != 4096 || p.LastWriteAt == "" {
		t.Fatalf("unexpected process details: %+v", p)
	}
	if strings.Contains(fmt.Sprintf("%+v", p), "private-value") {
		t.Fatal("command argument leaked")
	}
	stat("500")
	if got, _ := m.CronTaskDetails("file_search_server"); len(got.Processes) != 0 {
		t.Fatalf("reused PID exposed details: %+v", got)
	}
	stat("400")
	put(t, dir, "cgroup", "0::/system.slice/docker-0123456789ab.scope")
	if got, _ := m.CronTaskDetails("file_search_server"); len(got.Processes) != 0 {
		t.Fatalf("process moved outside Cron: %+v", got)
	}
}

func TestCronWritableFilesShowMountAndNewestMetadata(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux proc links")
	}
	dir := t.TempDir()
	put(t, dir, "mountinfo", "7 1 259:1 / /ssd rw - ext4 /dev/nvme0n1p1 rw\n"+
		"8 1 0:33 / /pool rw - zfs pool/nas rw\n")
	now := time.Now()
	for _, file := range []struct {
		id, mount, flags, relative string
		at                         time.Time
	}{
		{"3", "7", "02", "index/search.db-wal", now},
		{"4", "8", "01", "logs/search.log", now.Add(-time.Hour)},
		{"5", "7", "00", "private/ignore.txt", now},
		{"6", "7", "02", "index/search.db-wal", now},
	} {
		put(t, dir, file.relative, "test")
		actual := filepath.Join(dir, file.relative)
		if err := os.Chtimes(actual, file.at, file.at); err != nil {
			t.Fatal(err)
		}
		put(t, dir, "fdinfo/"+file.id, "flags:\t"+file.flags+"\nmnt_id:\t"+file.mount+"\n")
		if err := os.MkdirAll(filepath.Join(dir, "fd"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(actual, filepath.Join(dir, "fd", file.id)); err != nil {
			t.Fatal(err)
		}
	}
	got := describeCronFiles(dir, map[string]bool{"259:1": true})
	if len(got) != 2 || got[0].Kind != "索引线索" || !got[0].SelectedSSD ||
		got[0].Mount != "/ssd" || got[0].Source != "/dev/nvme0n1p1" ||
		got[1].SelectedSSD || got[1].Filesystem != "zfs" || got[1].Kind != "日志线索" {
		t.Fatalf("unexpected writable file details: %+v", got)
	}
}
