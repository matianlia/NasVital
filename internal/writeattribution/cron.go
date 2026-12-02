package writeattribution

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxCronRows = 40
	maxCronLog  = 256 << 10
)

var (
	cronMessage = regexp.MustCompile(`(?:^|\s)\([^)]*\)\s+CMD\s+\((.*)\)\s*$`)
	cronBusyBox = regexp.MustCompile(`(?i)^USER\s+\S+\s+pid\s+[0-9]+\s+cmd\s+(.+)$`)
	cronSyslog  = regexp.MustCompile(`(?i)\bcrond?(?:\[[0-9]+\])?:\s*`)
	safeName    = regexp.MustCompile(`^[a-zA-Z0-9_.+-]{1,100}$`)
	cronTiming  = regexp.MustCompile(`^[0-9a-zA-Z*/,-]+$`)
)

type CronTask struct {
	Name string `json:"name"`
	When string `json:"when"`
	From string `json:"source,omitempty"`
}

type CronSnapshot struct {
	Recent    []CronTask  `json:"recent"`
	Scheduled []CronTask  `json:"scheduled"`
	Running   []CronTask  `json:"running"`
	LogSource string      `json:"log_source"`
	Writes    []CronWrite `json:"writes"`
	Trace     *CronTrace  `json:"trace,omitempty"`
}

// CronInspector is a read-only, on-demand view of the host's cron metadata.
// Values shown in the UI exclude arguments, environment values, and raw logs.
type CronInspector struct {
	mu     sync.Mutex
	readAt time.Time
	last   CronSnapshot
}

func (c *CronInspector) Snapshot(procRoot string) CronSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.readAt) < 15*time.Second {
		return c.last
	}
	proc := attributionProcRoot(procRoot)
	host := filepath.Join(proc, "1", "root")
	out := CronSnapshot{
		Scheduled: configuredCron(host),
		Running:   runningCron(proc),
	}
	out.Recent, out.LogSource = loggedCron(host)
	c.last = out
	c.readAt = time.Now()
	return out
}

func loggedCron(root string) ([]CronTask, string) {
	if rows, ok := journalCron(root); ok && len(rows) > 0 {
		return rows, "journal"
	}
	for _, file := range []string{"cron.log", "cron", "syslog", "messages"} {
		data := readCronTail(filepath.Join(root, "var", "log", file))
		if rows := syslogCron(data); len(rows) > 0 {
			return rows, file
		}
	}
	return nil, ""
}

func journalCron(root string) ([]CronTask, bool) {
	binary := ""
	for _, name := range []string{"/usr/bin/journalctl", "/bin/journalctl"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(name, "/"))))
		if err == nil && info.Mode().IsRegular() {
			binary = name
			break
		}
	}
	if binary == "" {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// A fixed, read-only command uses the host's journalctl and libraries.
	// No request data becomes an argument and no shell is invoked.
	cmd := exec.CommandContext(ctx, "chroot", root, binary, "--quiet", "--no-pager",
		"--reverse", "--since=2 hours ago", "--lines=150", "--output=json",
		"-u", "cron.service", "-u", "crond.service")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C", "SYSTEMD_COLORS=0"}
	stdout, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil, false
	}
	data, readErr := io.ReadAll(io.LimitReader(stdout, maxCronLog))
	_ = stdout.Close()
	waitErr := cmd.Wait()
	if readErr != nil || (waitErr != nil && len(data) < maxCronLog) {
		return nil, false
	}
	return parseCronJournal(strings.NewReader(string(data))), true
}

func parseCronJournal(r io.Reader) []CronTask {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), maxCronLog)
	var rows []CronTask
	for sc.Scan() && len(rows) < maxCronRows {
		var entry struct {
			Message string `json:"MESSAGE"`
			At      string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal(sc.Bytes(), &entry) != nil {
			continue
		}
		usec, err := strconv.ParseInt(entry.At, 10, 64)
		name := loggedTaskName(entry.Message)
		if err == nil && name != "" {
			rows = append(rows, CronTask{Name: name, When: time.UnixMicro(usec).In(time.Local).Format("01-02 15:04:05")})
		}
	}
	return rows
}

func readCronTail(file string) string {
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	if info.Size() > maxCronLog {
		if _, err := f.Seek(-maxCronLog, io.SeekEnd); err != nil {
			return ""
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, maxCronLog))
	if err != nil {
		return ""
	}
	if info.Size() > maxCronLog {
		_, tail, _ := strings.Cut(string(data), "\n")
		return tail
	}
	return string(data)
}

func syslogCron(data string) []CronTask {
	lines := strings.Split(data, "\n")
	var rows []CronTask
	for i := len(lines) - 1; i >= 0 && len(rows) < maxCronRows; i-- {
		line := lines[i]
		prefix := cronSyslog.FindStringIndex(line)
		if prefix == nil {
			continue
		}
		name := loggedTaskName(line[prefix[1]:])
		if name == "" {
			continue
		}
		fields := strings.Fields(line[:prefix[0]])
		at := ""
		if len(fields) > 0 {
			switch {
			case len(fields[0]) >= 20:
				if stamp, err := time.Parse(time.RFC3339Nano, fields[0]); err == nil {
					at = stamp.In(time.Local).Format("01-02 15:04:05")
				}
			case len(fields) >= 3 && len(fields[0]) == 3 && len(fields[2]) == 8:
				if stamp, err := time.Parse("Jan 2 15:04:05", strings.Join(fields[:3], " ")); err == nil {
					at = stamp.Format("01-02 15:04:05")
				}
			}
		}
		rows = append(rows, CronTask{Name: name, When: at})
	}
	return rows
}

func loggedTaskName(message string) string {
	match := cronMessage.FindStringSubmatch(message)
	if len(match) == 2 {
		return taskName(strings.Fields(match[1]))
	}
	match = cronBusyBox.FindStringSubmatch(strings.TrimSpace(message))
	if len(match) == 2 {
		return taskName(strings.Fields(match[1]))
	}
	return ""
}

func configuredCron(root string) []CronTask {
	etc := filepath.Join(root, "etc")
	files := []string{filepath.Join(etc, "crontab")}
	if entries, err := os.ReadDir(filepath.Join(etc, "cron.d")); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && safeName.MatchString(entry.Name()) {
				files = append(files, filepath.Join(etc, "cron.d", entry.Name()))
			}
			if len(files) == maxCronRows {
				break
			}
		}
	}
	systemFiles := len(files)
	files = append(files, filepath.Join(root, "var", "spool", "cron", "crontabs", "root"), filepath.Join(etc, "crontabs", "root"))
	var rows []CronTask
	for i, file := range files {
		for _, line := range strings.Split(readCronTail(file), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") {
				continue
			}
			fields := strings.Fields(trimmed)
			scheduleFields := 5
			if len(fields) > 0 && strings.HasPrefix(fields[0], "@") {
				scheduleFields = 1
			}
			commandOffset := scheduleFields
			if i < systemFiles {
				commandOffset++ // system crontabs include a user column
			}
			if len(fields) <= commandOffset {
				continue
			}
			if !validCronTiming(fields[:scheduleFields]) {
				continue
			}
			name := taskName(fields[commandOffset:])
			if name != "" {
				source, _ := filepath.Rel(root, file)
				rows = append(rows, CronTask{Name: name, When: strings.Join(fields[:scheduleFields], " "), From: "/" + filepath.ToSlash(source)})
			}
			if len(rows) == maxCronRows {
				return rows
			}
		}
	}
	return rows
}

func validCronTiming(fields []string) bool {
	if len(fields) == 1 {
		switch fields[0] {
		case "@reboot", "@yearly", "@annually", "@monthly", "@weekly", "@daily", "@midnight", "@hourly":
			return true
		default:
			return false
		}
	}
	for _, f := range fields {
		if !cronTiming.MatchString(f) {
			return false
		}
	}
	return true
}

func taskName(fields []string) string {
	for i, field := range fields {
		if strings.Contains(field, "=") {
			// A quoted or escaped assignment can span several whitespace
			// fields. Skip the record rather than exposing part of its value.
			if strings.ContainsAny(field, "'\"\\") {
				return ""
			}
			continue
		}
		field = strings.Trim(field, "'\"")
		if field == "exec" {
			continue
		}
		name := path.Base(field)
		if !safeName.MatchString(name) || strings.HasPrefix(name, "-") {
			return ""
		}
		switch name {
		case "sh", "bash", "dash", "ash", "zsh", "python", "python3", "perl", "ruby", "run-parts":
			if i+1 < len(fields) {
				script := strings.Trim(fields[i+1], "'\"")
				base := path.Base(script)
				if strings.Contains(script, "/") && !strings.HasPrefix(script, "-") && safeName.MatchString(base) {
					return base
				}
			}
		}
		return name
	}
	return ""
}

func runningCron(proc string) []CronTask {
	entries, err := os.ReadDir(proc)
	if err != nil {
		return nil
	}
	var rows []CronTask
	for _, entry := range entries {
		if _, err := strconv.ParseUint(entry.Name(), 10, 32); err != nil || !entry.IsDir() {
			continue
		}
		dir := filepath.Join(proc, entry.Name())
		group := readText(filepath.Join(dir, "cgroup"))
		isCron := false
		for _, line := range strings.Split(group, "\n") {
			if strings.HasSuffix(line, "/cron.service") || strings.HasSuffix(line, "/crond.service") {
				isCron = true
				break
			}
		}
		if !isCron {
			continue
		}
		name := readText(filepath.Join(dir, "comm"))
		switch strings.ToLower(name) {
		case "cron", "crond", "crond.sh":
			continue
		}
		if safeName.MatchString(name) {
			rows = append(rows, CronTask{Name: name, When: "PID " + entry.Name()})
		}
		if len(rows) == maxCronRows {
			break
		}
	}
	return rows
}
