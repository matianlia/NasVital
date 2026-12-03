package writeattribution

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCronTraceDecodeAndMap(t *testing.T) {
	line := `{"type":"printf","data":"write\t421\t4096\t270532610\tfile_search_ser\tmonitor.sh\tfile_search_server\tsearch.db\t/mnt/pool/search.db\n"}`
	kind, payload, _ := decodeTraceLine([]byte(line))
	row, ok := parseTraceWrite(payload, map[string]bool{"258:2": true})
	if kind != "write" || !ok || !row.Selected || row.Bytes != 4096 || row.Process != "file_search_server" || row.Path != "/mnt/pool/search.db" || row.Parent != "monitor.sh" || row.PID != 421 {
		t.Fatalf("unexpected event: %q, %+v", kind, row)
	}
	row, ok = parseTraceWrite("7\t12\t0\tlogger\tcron\tbusybox\tapp.log\t", map[string]bool{"0:0": true})
	if !ok || row.Selected || row.Path != "app.log" {
		t.Fatalf("unknown backing device with filename fallback: %+v", row)
	}
	if _, ok := parseTraceWrite("7\t-1\t0\tlogger\tcron\tbusybox\tapp.log\t", nil); ok {
		t.Fatal("a failed write must not be accepted")
	}
	kind, _, lost := decodeTraceLine([]byte(`{"type":"lost_events","data":{"events":19}}`))
	if kind != "lost" || lost != 19 {
		t.Fatalf("lost event accounting: %q, %d", kind, lost)
	}
}

func TestCronTraceRetainsTotalsWhenDetailIsCapped(t *testing.T) {
	var m cronTraceMeter
	now := time.Unix(0, 0).Add(2 * window)
	for range 2 {
		m.record(now, CronTraceRow{Process: "indexer", Path: "/db", Selected: true, Bytes: 30}, 0)
	}
	for i := range traceBucketLimit {
		m.record(now, CronTraceRow{Process: "logger", Path: string(rune('A' + i)), Bytes: 1}, 0)
	}
	m.record(now, CronTraceRow{}, 3)
	out := m.snapshot(now)
	if out.Bytes != 60+traceBucketLimit || out.SelectedBytes != 60 || out.UnmappedBytes != traceBucketLimit ||
		out.LostEvents != 3 || out.OmittedBytes != traceBucketLimit-traceDisplayRows+1 {
		t.Fatalf("unexpected totals: %+v", out)
	}
	if row := out.Rows[0]; row.Path != "/db" || row.Writes != 2 || row.Bytes != 60 {
		t.Fatalf("unexpected top writer: %+v", row)
	}
	if top := out.Processes[0]; top.Name != "indexer" || top.Bytes != 60 || top.SelectedBytes != 60 {
		t.Fatalf("unexpected process rollup: %+v", top)
	}
	if logger := out.Processes[1]; logger.UnknownBytes != traceBucketLimit || logger.Writes != traceBucketLimit {
		t.Fatalf("process rollup dropped omitted file writes: %+v", logger)
	}
	if out := m.snapshot(now.Add(window + writeWindowWidth)); out.Bytes != 0 || len(out.Rows) > 0 {
		t.Fatalf("expired events remained: %+v", out)
	}
}

func TestCronTraceWindowRetainsLargeFilesAndIdentifiesOtherDevices(t *testing.T) {
	var m cronTraceMeter
	now := time.Now().Truncate(writeWindowWidth)
	for i := range traceBucketLimit {
		m.record(now, CronTraceRow{Process: "logger", Path: string(rune('A' + i)), Bytes: 1}, 0)
	}
	m.record(now, CronTraceRow{Process: "indexer", Path: "/index/new", Device: "179:4", Bytes: 4096}, 0)
	m.record(now.Add(writeWindowWidth), CronTraceRow{Process: "logger", Path: "/later", Bytes: 9}, 0)
	out := m.snapshotWindow(now.Add(writeWindowWidth), now)
	if out.Bytes != 4096+traceBucketLimit || out.Rows[0].Path != "/index/new" ||
		out.Processes[0].OtherBytes != 4096 || out.Processes[1].UnknownBytes != traceBucketLimit {
		t.Fatalf("incorrect time window or large file was omitted: %+v", out)
	}
}

func TestCronTraceKernel(t *testing.T) {
	if os.Getenv("NASVITAL_TEST_CRON_BPF") != "1" {
		t.Skip("requires a privileged Linux test container with bpftrace and host PID/cgroup namespaces")
	}
	bin, err := exec.LookPath("bpftrace")
	if err != nil {
		t.Fatal(err)
	}
	var cgroup string
	for _, line := range strings.Split(readText("/proc/self/cgroup"), "\n") {
		if group, ok := strings.CutPrefix(line, "0::"); ok && group != "/" {
			cgroup = filepath.Join("/proc/1/root/sys/fs/cgroup", group)
		}
	}
	if cgroup == "" {
		t.Fatal("could not verify the test container's cgroup")
	}
	if _, err := os.Stat(cgroup); err != nil {
		t.Fatal(err)
	}
	var meter cronTraceMeter
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := prepareTraceFS(ctx); err != nil {
		t.Fatalf("prepare container tracefs: %v", err)
	}
	functions := traceWriteFunctions()
	t.Logf("Tracing %v in %s", functions, cgroup)
	done := make(chan bool, 1)
	go func() {
		done <- meter.run(ctx, bin, cronTraceTargets{groups: []string{cgroup}}, functions, true, os.Stderr)
	}()
	for meter.snapshot(time.Now()).Status != "running" {
		select {
		case <-done:
			t.Fatalf("path probe did not start: %+v", meter.snapshot(time.Now()))
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
	file := filepath.Join(t.TempDir(), "short-cron-write.txt")
	cmd := exec.Command(os.Args[0], "-test.run", "^TestCronTraceWriteHelper$")
	cmd.Env = append(os.Environ(), "NASVITAL_TEST_WRITE_FILE="+file)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		for _, row := range meter.snapshot(time.Now()).Rows {
			if row.Path == file && row.Bytes == 10 && row.Writes == 1 && row.PID == uint32(cmd.Process.Pid) {
				cancel()
				<-done
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("the exited task's write did not reach the collector: %+v", meter.snapshot(time.Now()))
}

func TestCronTraceWriteHelper(t *testing.T) {
	if file := os.Getenv("NASVITAL_TEST_WRITE_FILE"); file != "" {
		if err := os.WriteFile(file, []byte("cron-event"), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
