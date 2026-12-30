package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aliyun-ddns/internal/config"
	"aliyun-ddns/internal/ddns"
)

var (
	version   = "1.2.0"
	commit    = "unknown"
	buildDate = "unknown"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.SetPrefix("aliyun-ddns: ")

	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		if err == flag.ErrHelp {
			return
		}
		log.Fatalf("加载配置失败：%v", err)
	}
	if cfg.Version {
		fmt.Printf("aliyun-ddns %s\ncommit: %s\nbuild date: %s\n", version, commit, buildDate)
		return
	}
	if !cfg.Enabled {
		log.Println("服务已禁用，退出")
		return
	}

	log.Printf("服务启动：接口=%s，检测间隔=%d 秒，域名=%s，主机记录=%s，TTL=%d",
		cfg.Interface, cfg.Interval, cfg.Domain, cfg.RR, cfg.TTL)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ddns.New(cfg).Run(ctx)
	log.Println("服务已退出")
}
