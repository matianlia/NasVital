package writeattribution

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDockerWriteRowsUseOnlySelectedDevice(t *testing.T) {
	root := t.TempDir()
	putDockerFile(t, filepath.Join(root, "cgroup.controllers"), "io")
	for i := range 13 {
		putDockerFile(t, filepath.Join(root, "docker", fmt.Sprintf("%064x", i+1), "io.stat"), "259:0 wbytes=1000\n259:1 wbytes=4000\n")
	}
	m := &Monitor{device: "nvme0n1"}
	now := time.Now().Truncate(time.Minute)
	for sampleIndex := range 3 {
		for i := range 13 {
			selected := 1000 + i*sampleIndex
			if sampleIndex == 2 && i == 1 {
				selected = 1000 + i // this container was idle in the last interval
			}
			if sampleIndex == 2 && i == 2 {
				selected = 0 // a counter reset must not appear as actual zero writes
			}
			putDockerFile(t, filepath.Join(root, "docker", fmt.Sprintf("%064x", i+1), "io.stat"), fmt.Sprintf("259:0 wbytes=%d\n259:1 wbytes=%d\n", selected, 4000+sampleIndex*10000))
		}
		groups, ok := readGroups(root, "259:0")
		m.record(sample{at: now.Add(time.Duration(sampleIndex) * 5 * time.Second), id: "disk", sectors: uint64(100 + sampleIndex), groups: groups, groupsOK: ok}, nil, "")
	}
	out := m.snapshot(now.Add(10*time.Second), false)
	if len(out.DockerWrites) != 13 || len(out.GroupWriters) != 10 || out.DockerRecentSeconds != 5 {
		t.Fatalf("incorrect Docker coverage or list size: %+v", out)
	}
	byID := make(map[string]DockerWrite)
	for _, row := range out.DockerWrites {
		byID[row.ID] = row
	}
	for _, c := range []struct {
		id            int
		total, recent uint64
	}{{13, 24, 12}, {2, 1, 0}} {
		row := byID[fmt.Sprintf("%064x", c.id)]
		if row.Bytes != c.total || row.RecentBytes == nil || *row.RecentBytes != c.recent {
			t.Fatalf("incorrect selected-device delta: %+v", row)
		}
	}
	if reset := byID[fmt.Sprintf("%064x", 3)]; reset.Bytes != 2 || reset.RecentBytes != nil {
		t.Fatalf("reset reported as a valid last interval: %+v", reset)
	}
}

func TestDockerMetadataCustomRoot(t *testing.T) {
	proc := t.TempDir()
	id := strings.Repeat("a", 64)
	key := "/system.slice/docker-" + id + ".scope"
	if dockerCgroupID(key) != id || dockerCgroupID("/system.slice/docker.service") != "" || dockerCgroupID("/system.slice/libpod-"+id+".scope") != "" {
		t.Fatal("invalid Docker cgroup classification")
	}
	daemon := filepath.Join(proc, "15")
	putDockerFile(t, filepath.Join(daemon, "comm"), "dockerd\n")
	putDockerFile(t, filepath.Join(daemon, "cmdline"), "dockerd\x00--config-file=/settings/docker.json\x00")
	putDockerFile(t, filepath.Join(daemon, "root", "settings", "docker.json"), `{"data-root":"/pool/docker"}`)
	putDockerFile(t, filepath.Join(daemon, "root", "pool", "docker", "containers", id, "config.v2.json"), `{"Name":"/reader","Config":{"Env":["SECRET=hidden"]}}`)
	groups := map[string]groupCounter{key: {dockerID: id}}
	var names dockerNames
	names.resolve(proc, groups, time.Now())
	if groups[key].dockerName != "reader" {
		t.Fatalf("the custom root did not resolve the container's name: %+v", groups[key])
	}
}

func putDockerFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
