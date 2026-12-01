package writeattribution

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// VMDisk compares independent counters over exactly the same sample intervals.
type VMDisk struct {
	Name string `json:"name"`
	Disk string `json:"disk"`
	Source string `json:"source"`
	OnSSD bool `json:"on_ssd"`
	Bytes uint64 `json:"bytes"`
	SSDBytes uint64 `json:"ssd_bytes"`
	Seconds int `json:"seconds"`
	LastBytes uint64 `json:"last_bytes"`
	LastSSDBytes uint64 `json:"last_ssd_bytes"`
	LastSeconds int `json:"last_seconds"`
	LastAt time.Time `json:"last_at"`
}

type vmCounter struct {
	row VMDisk
	value uint64
}

type vmWindow struct {
	since time.Time
	rows map[string]VMDisk
}

type vmMeter struct {
	at time.Time
	device string
	sectors uint64
	prev map[string]vmCounter
	history []vmWindow
	note string
}

func vmGuest(args []string) string {
	for i, arg := range args {
		if arg == "-name" && i+1 < len(args) {
			name, _, _ := strings.Cut(args[i+1], ",")
			return strings.TrimPrefix(name, "guest=")
		}
	}
	return ""
}

type virtBlock struct { name, disk, path string; written uint64 }

func parseVirtBlocks(raw string) []virtBlock {
	var blocks []virtBlock
	for _, domain := range strings.Split(raw, "Domain: '")[1:] {
		name, fields, ok := strings.Cut(domain, "'\n")
		if !ok { continue }
		values := map[string]string{}
		for _, line := range strings.Split(fields, "\n") {
			key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
			if ok { values[key] = value }
		}
		for k, value := range values {
			if !strings.HasPrefix(k, "block.") || !strings.HasSuffix(k, ".wr.bytes") { continue }
			prefix := strings.TrimSuffix(k, "wr.bytes")
			n, err := strconv.ParseUint(value, 10, 64)
			if err == nil && values[prefix+"name"] != "" {
				blocks = append(blocks, virtBlock{name, values[prefix+"name"], values[prefix+"path"], n})
			}
		}
	}
	return blocks
}

// Use only the host's read-only libvirt connection. No guest access is required.
func virtBlocks(proc string) []virtBlock {
	root := filepath.Join(proc, "1", "root")
	for _, bin := range []string{"/usr/bin/virsh", "/bin/virsh"} {
		if _, err := os.Stat(filepath.Join(root, bin)); err != nil { continue }
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		cmd := exec.CommandContext(ctx, "chroot", root, bin, "--readonly", "--connect", "qemu:///system", "domstats", "--block", "--running", "--raw")
		cmd.Env = []string{"LC_ALL=C", "PATH=/usr/sbin:/usr/bin:/sbin:/bin"}
		out, err := cmd.Output()
		cancel()
		if err == nil { return parseVirtBlocks(string(out)) }
		break
	}
	return nil
}

// Match the image to an actual open descriptor and a selected device mount.
// Stacked or multi-device filesystems remain unverified.
func verifiedVMImage(dir, image string, ids map[string]bool) bool {
	if !filepath.IsAbs(image) { return false }
	mounts := readMounts(dir)
	fds, _ := os.ReadDir(filepath.Join(dir, "fd"))
	for _, fd := range fds {
		target, err := os.Readlink(filepath.Join(dir, "fd", fd.Name()))
		if err != nil || target != image { continue }
		info, err := os.Open(filepath.Join(dir, "fdinfo", fd.Name()))
		if err != nil { continue }
		id, writable, known := descriptor(info)
		info.Close()
		m := mounts[id]
		if known && writable && ids[m.deviceID] && (m.fsType == "ext4" || m.fsType == "xfs") { return true }
	}
	return false
}

func vmCounters(proc string, ids map[string]bool) (map[string]vmCounter, string) {
	out := map[string]vmCounter{}
	dirs, err := os.ReadDir(proc)
	if err != nil { return out, "无法读取宿主机进程。" }
	var blocks []virtBlock
	queried := false
	detected := 0
	for _, entry := range dirs {
		if _, err := strconv.Atoi(entry.Name()); err != nil { continue }
		dir := filepath.Join(proc, entry.Name())
		exe, _ := os.Readlink(filepath.Join(dir,"exe"))
		base := filepath.Base(strings.TrimSuffix(exe," (deleted)"))
		if !strings.HasPrefix(base,"qemu-system-") && base != "qemu-kvm" && base != "kvm" { continue }
		detected++
		start := startTime(readText(filepath.Join(dir,"stat")))
		if start == "" { continue }
		args := strings.Split(readText(filepath.Join(dir,"cmdline")), "\x00")
		name := vmGuest(args)
		key := entry.Name()+"/"+start
		if !queried { blocks = virtBlocks(proc); queried = true }
		matched := map[string]vmCounter{}
		for _, block := range blocks {
			if block.name != name || name == "" { continue }
			row := VMDisk{Name:name, Disk:block.disk, Source:"disk", OnSSD:verifiedVMImage(dir,block.path,ids)}
			matched[key+"\x00"+block.disk+"\x00"+block.path] = vmCounter{row,block.written}
		}
		if len(matched) == 0 {
			n, _, ok := processWriteBytes(readText(filepath.Join(dir,"io")))
			if name == "" { name = "QEMU PID "+entry.Name() }
			if ok { matched[key] = vmCounter{VMDisk{Name:name,Source:"process"},n} }
		}
		if startTime(readText(filepath.Join(dir,"stat"))) == start {
			for k, v := range matched { out[k] = v }
		}
	}
	if detected == 0 { return out, "本次未发现可识别的宿主机 QEMU 进程。" }
	if len(out) == 0 { return out, "发现 QEMU，但未读到写入计数。" }
	return out, fmt.Sprintf("发现 %d 个 QEMU 进程。每分钟采样一次。",detected)
}

func (v *vmMeter) record(at time.Time, device string, sectors uint64, cur map[string]vmCounter, note string) {
	if device != v.device { v.history = nil }
	span := at.Sub(v.at)
	if device == v.device && sectors >= v.sectors && span > 0 && span <= maxInterval {
		w := vmWindow{v.at,map[string]VMDisk{}}
		for k, c := range cur {
			p, ok := v.prev[k]
			if !ok || c.value < p.value { continue }
			r := c.row
			r.OnSSD = r.OnSSD && p.row.OnSSD
			r.Bytes, r.SSDBytes, r.Seconds = c.value-p.value, (sectors-v.sectors)*512, int(span.Seconds())
			r.LastBytes, r.LastSSDBytes, r.LastSeconds, r.LastAt = r.Bytes, r.SSDBytes, r.Seconds, at
			w.rows[k] = r
		}
		v.history = append(v.history,w)
	}
	for len(v.history)>0 && v.history[0].since.Before(at.Add(-window)) { v.history=v.history[1:] }
	v.at,v.device,v.sectors,v.prev,v.note = at,device,sectors,cur,note
}

func (v *vmMeter) snapshot(now time.Time) []VMDisk {
	totals := map[string]VMDisk{}
	for _, w := range v.history {
		if w.since.Before(now.Add(-window)) { continue }
		for k,r := range w.rows {
			t,ok := totals[k]
			if !ok { t = r } else {
				t.LastBytes, t.LastSSDBytes, t.LastSeconds, t.LastAt = r.LastBytes, r.LastSSDBytes, r.LastSeconds, r.LastAt
				t.Bytes += r.Bytes
				t.SSDBytes += r.SSDBytes
				t.Seconds += r.Seconds
				t.OnSSD = t.OnSSD && r.OnSSD
			}
			totals[k] = t
		}
	}
	rows := make([]VMDisk,0,len(totals))
	for _,r := range totals { rows=append(rows,r) }
	sort.Slice(rows,func(i,j int)bool{
		if rows[i].Bytes != rows[j].Bytes { return rows[i].Bytes > rows[j].Bytes }
		return rows[i].Name+rows[i].Disk < rows[j].Name+rows[j].Disk
	})
	return rows
}
