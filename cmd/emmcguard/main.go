// EmmcGuard：极空间等 NAS 的 eMMC 系统盘寿命实时监控面板。
// 把内核暴露的 life_time / pre_eol_info 寄存器翻译成普通用户能看懂的健康状态，
// 并保留历史趋势，方便在芯片真正报废前发现劣化信号。
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"emmcguard/internal/server"
	webui "emmcguard/web"
)

var version = "0.3.2-dev"

func main() {
	listen := flag.String("listen", envOr("EMMCGUARD_LISTEN", ":5000"), "监听地址")
	sysRoot := flag.String("sysroot", envOr("EMMCGUARD_SYSROOT", "/host/sys"), "主机 /sys 的挂载路径")
	procRoot := flag.String("procroot", envOr("EMMCGUARD_PROCROOT", "/host/proc"), "主机 /proc 的挂载路径（用于实时写入速率/IOPS 统计）")
	dataDir := flag.String("data", envOr("EMMCGUARD_DATA", "/data"), "历史数据存放目录")
	interval := flag.Duration("interval", envDurationOr("EMMCGUARD_INTERVAL", 5*time.Minute), "后台扫描间隔")
	retain := flag.Duration("retain", envDurationOr("EMMCGUARD_RETAIN", 180*24*time.Hour), "历史数据保留时长")
	minGap := flag.Duration("mingap", envDurationOr("EMMCGUARD_MINGAP", time.Hour), "同设备两次落盘最小间隔")
	demo := flag.Bool("demo", envBoolOr("EMMCGUARD_DEMO", false), "演示模式：用虚构数据展示界面效果，不读取真实硬件（仅用于预览/开发，生产部署不要开启）")
	attributionDisk := flag.String("attribution-disk", envOr("EMMCGUARD_ATTRIBUTION_DISK", ""), "24h write attribution SSD, e.g. nvme0n1")
	attributionPath := flag.String("attribution-path", envOr("EMMCGUARD_ATTRIBUTION_PATH", ""), "Optional host directory used for active file hints")
	cronTrace := flag.Bool("cron-write-trace", envBoolOr("EMMCGUARD_CRON_WRITE_TRACE", false), "Capture host Cron file writes using bpftrace")
	flag.Parse()

	cfg := server.Config{
		Listen:          *listen,
		SysRoot:         *sysRoot,
		ProcRoot:        *procRoot,
		DataDir:         *dataDir,
		ScanInterval:    *interval,
		Retain:          *retain,
		MinGap:          *minGap,
		WebFS:           webui.Files,
		Version:         version,
		Demo:            *demo,
		AttributionDisk: *attributionDisk,
		AttributionPath: *attributionPath,
		CronTrace:       *cronTrace,
	}

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("初始化失败：%v", err)
	}

	// 监听 SIGINT/SIGTERM 信号，容器停止前优雅刷盘保存当日累计写入记录
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("收到退出信号 %v，正在刷盘保存历史统计并优雅退出…", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	if err := srv.Run(); err != nil {
		srv.Close()
		log.Fatalf("服务退出：%v", err)
	}
	srv.Close()
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envDurationOr(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func envBoolOr(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}
