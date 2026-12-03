package writeattribution

import (
	"encoding/json"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type DockerWrite struct {
	ID          string  `json:"id"`
	Name        string  `json:"name,omitempty"`
	Bytes       uint64  `json:"bytes"`
	RecentBytes *uint64 `json:"recent_bytes,omitempty"`
}

func dockerCgroupID(key string) string {
	parts := strings.Split(strings.Trim(key, "/"), "/")
	for i, part := range parts {
		match := containerID.FindStringSubmatch(part)
		if match == nil {
			continue
		}
		if part == "docker-"+match[1]+".scope" || (part == match[1] && i > 0 && parts[i-1] == "docker") {
			return match[1]
		}
	}
	return ""
}

type dockerNames struct {
	nextLookup time.Time
	roots      []string
	names      map[string]string
}

// Resolve names from Docker's local metadata without using the Docker API socket.
// The metadata is optional, so the cgroup ID always remains the row's identity.
func (d *dockerNames) resolve(proc string, groups map[string]groupCounter, now time.Time) {
	if !now.Before(d.nextLookup) {
		d.roots, d.names = nil, make(map[string]string)
		d.nextLookup = now.Add(time.Minute)
	}
	for key, counter := range groups {
		id := counter.dockerID
		if len(id) != 64 {
			continue
		}
		if d.roots == nil {
			d.roots = dockerMetadataRoots(proc)
		}
		name, cached := d.names[id]
		if !cached {
			for _, root := range d.roots {
				var record struct{ Name string }
				if readDockerJSON(filepath.Join(root, id, "config.v2.json"), &record) {
					name = strings.TrimPrefix(strings.TrimSpace(record.Name), "/")
					if name != "" {
						break
					}
				}
			}
			d.names[id] = name
		}
		counter.dockerName = name
		groups[key] = counter
	}
}

func dockerMetadataRoots(proc string) []string {
	var roots []string
	seen := make(map[string]bool)
	add := func(hostRoot, dataRoot string) {
		if path.IsAbs(dataRoot) {
			root := filepath.Join(hostRoot, filepath.FromSlash(path.Clean(dataRoot)), "containers")
			if !seen[root] {
				roots = append(roots, root)
				seen[root] = true
			}
		}
	}
	configRoot := func(root, configFile string) string {
		var config struct {
			DataRoot string `json:"data-root"`
		}
		if path.IsAbs(configFile) {
			readDockerJSON(filepath.Join(root, filepath.FromSlash(path.Clean(configFile))), &config)
		}
		return config.DataRoot
	}
	entries, _ := os.ReadDir(proc)
	for _, entry := range entries {
		if _, err := strconv.ParseUint(entry.Name(), 10, 32); err != nil {
			continue
		}
		dir := filepath.Join(proc, entry.Name())
		if readText(filepath.Join(dir, "comm")) != "dockerd" {
			continue
		}
		args := strings.Split(readText(filepath.Join(dir, "cmdline")), "\x00")
		root := filepath.Join(dir, "root")
		dataRoot, configFile := dockerDaemonPaths(args)
		if dataRoot == "" {
			dataRoot = configRoot(root, configFile)
		}
		add(root, dataRoot)
		add(root, "/var/lib/docker")
	}
	host := filepath.Join(proc, "1", "root")
	add(host, configRoot(host, "/etc/docker/daemon.json"))
	add(host, "/var/lib/docker")
	return roots
}

func dockerDaemonPaths(args []string) (root, config string) {
	config = "/etc/docker/daemon.json"
	for i := 1; i < len(args); i++ {
		key, value, inline := strings.Cut(args[i], "=")
		switch key {
		case "--data-root", "--graph", "-g", "--config-file":
			if !inline && i+1 < len(args) {
				i++
				value = args[i]
			}
			if key == "--config-file" {
				config = value
			} else {
				root = value
			}
		}
	}
	return root, config
}

func readDockerJSON(file string, out any) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	return json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(out) == nil
}
