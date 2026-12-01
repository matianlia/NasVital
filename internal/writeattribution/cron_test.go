package writeattribution

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestCronInspectorReadsHostTasksWithoutRawArguments(t *testing.T) {
	proc := t.TempDir()
	root := filepath.Join(proc, "1", "root")
	put(t, root, "etc/crontab", "# comment\nMAILTO=private@example.test\n*/5 * * * * root /bin/sh /opt/tasks/housekeeping.sh --secret private-value\n")
	put(t, root, "etc/cron.d/nas", "@hourly root /usr/local/bin/sync-index --token private-value\n@unrecognized root /never\n")
	put(t, root, "var/spool/cron/crontabs/root", "0 2 * * * /usr/bin/report private-value\n")
	put(t, root, "var/log/syslog", "Dec  1 12:31:00 host cron[21]: (root) CMD (/bin/sh /opt/tasks/housekeeping.sh --secret private-value)\n"+
		"2026-12-01T12:32:00+08:00 host crond[30]: USER root pid 33 cmd /usr/local/bin/sync-index --token private-value\n"+
		"Dec  1 12:33:00 host cron[21]: (root) CMD (TOKEN='private private-tail' /usr/local/bin/private)\n"+
		"Dec  1 12:33:00 host unrelated[22]: (root) CMD (/not-cron)\n")
	put(t, proc, "20/cgroup", "0::/system.slice/cron.service")
	put(t, proc, "20/comm", "cron")
	put(t, proc, "21/cgroup", "0::/system.slice/cron.service")
	put(t, proc, "21/comm", "housekeeping")
	put(t, proc, "22/cgroup", "0::/system.slice/docker-0123456789ab.scope")
	put(t, proc, "22/comm", "container-cron")

	var inspector CronInspector
	got := inspector.Snapshot(proc)
	if len(got.Recent) != 2 || got.Recent[0].Name != "sync-index" || got.Recent[1].Name != "housekeeping.sh" ||
		got.Recent[1].When != "12-01 12:31:00" || got.LogSource != "syslog" {
		t.Fatalf("unexpected log records: %+v", got.Recent)
	}
	if len(got.Scheduled) != 3 || got.Scheduled[0].When != "*/5 * * * *" ||
		got.Scheduled[1].From != "/etc/cron.d/nas" || got.Scheduled[2].Name != "report" {
		t.Fatalf("unexpected system schedule: %+v", got.Scheduled)
	}
	if len(got.Running) != 1 || got.Running[0].Name != "housekeeping" || got.Running[0].When != "PID 21" {
		t.Fatalf("unexpected running tasks: %+v", got.Running)
	}
	serialized, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, excluded := range []string{"private-value", "private-tail", "private@example.test", "not-cron", "container-cron"} {
		if strings.Contains(string(serialized), excluded) {
			t.Fatalf("unexpected task data in response: %s", excluded)
		}
	}
}

func TestParseCronJournal(t *testing.T) {
	got := parseCronJournal(strings.NewReader(`{"MESSAGE":"(root) CMD (TOKEN=private /usr/bin/python3 /opt/jobs/update.py --token private)","__REALTIME_TIMESTAMP":"1796099520000000"}
{"MESSAGE":"Started cron.service","__REALTIME_TIMESTAMP":"1796099520000000"}
{"MESSAGE":"(root) CMD (skip)","__REALTIME_TIMESTAMP":"invalid"}
{"MESSAGE":[0,1,2],"__REALTIME_TIMESTAMP":"1796099520000000"}`))
	if len(got) != 1 || got[0].Name != "update.py" || got[0].When == "" {
		t.Fatalf("unexpected journal entries: %+v", got)
	}
}
