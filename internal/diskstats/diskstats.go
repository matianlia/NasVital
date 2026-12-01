// Package diskstats 解析内核暴露的 /proc/diskstats，用于计算块设备的实时读写速率与 IOPS。
// 这是和 life_time/pre_eol_info（寿命寄存器，变化很慢）完全独立的另一套数据源：
// diskstats 里的计数器每次 I/O 都会累加，需要两次采样做差值才能算出"速率"。
package diskstats

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RawStat 是某个块设备在某一时刻的原始累计计数器值（直接来自内核，单调递增，重启后清零）。
type RawStat struct {
	Device          string
	DeviceID        string // 内核块设备号 major:minor
	ReadsCompleted  uint64 // 第 4 列：成功完成的读请求次数
	SectorsRead     uint64 // 第 6 列：读取的扇区数（每扇区固定 512 字节）
	WritesCompleted uint64 // 第 8 列：成功完成的写请求次数
	SectorsWritten  uint64 // 第 10 列：写入的扇区数（每扇区固定 512 字节，与物理块大小无关）
}

// ReadRaw 读取 procRoot/diskstats；若默认 "/host/proc" 未挂载，自动回退读取容器自带的 "/proc/diskstats"。
func ReadRaw(procRoot string) (map[string]RawStat, error) {
	if procRoot == "" {
		procRoot = "/proc"
	}
	path := filepath.Join(procRoot, "diskstats")
	if procRoot == "/host/proc" {
		if _, err := os.Stat(path); err != nil {
			path = "/proc/diskstats"
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make(map[string]RawStat)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 10 {
			continue
		}
		name := fields[2]
		reads, _ := strconv.ParseUint(fields[3], 10, 64)
		sectorsRead, _ := strconv.ParseUint(fields[5], 10, 64)
		writes, err1 := strconv.ParseUint(fields[7], 10, 64)
		sectorsWritten, err2 := strconv.ParseUint(fields[9], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		out[name] = RawStat{
			Device:          name,
			DeviceID:        fields[0] + ":" + fields[1],
			ReadsCompleted:  reads,
			SectorsRead:     sectorsRead,
			WritesCompleted: writes,
			SectorsWritten:  sectorsWritten,
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
