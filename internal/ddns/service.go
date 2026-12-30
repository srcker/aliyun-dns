package ddns

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"aliyun-ddns/internal/aliyun"
	"aliyun-ddns/internal/config"
	"aliyun-ddns/internal/network"
)

// Service 负责读取 WAN 地址并同步到阿里云 DNS。
type Service struct {
	config config.Config
	client *aliyun.Client
}

func New(cfg config.Config) *Service {
	return &Service{
		config: cfg,
		client: aliyun.NewClient(aliyun.Config{
			AccessKeyID:     cfg.AccessKeyID,
			AccessKeySecret: cfg.AccessKeySecret,
			Endpoint:        cfg.Endpoint,
			Domain:          cfg.Domain,
			RR:              cfg.RR,
			Line:            cfg.Line,
			TTL:             cfg.TTL,
		}),
	}
}

// Sync 执行一次 IPv4 / IPv6 DNS 同步。
func (s *Service) Sync(ctx context.Context) error {
	var failures []string

	if s.config.IPv4Enabled {
		ip, err := network.GetIPv4(s.config.Interface)
		if err == nil {
			log.Printf("检测到 IPv4：%s", ip)
			err = s.client.UpdateRecord(ctx, "A", ip.String())
		}
		if err != nil {
			failures = append(failures, "IPv4: "+err.Error())
		}
	}

	if s.config.IPv6Enabled {
		ip, err := network.GetIPv6(s.config.Interface)
		if err == nil {
			log.Printf("检测到 IPv6：%s", ip)
			err = s.client.UpdateRecord(ctx, "AAAA", ip.String())
		}
		if err != nil {
			failures = append(failures, "IPv6: "+err.Error())
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%s", strings.Join(failures, "; "))
	}
	return nil
}

// Run 按配置间隔持续执行同步；启动后立即执行第一次同步。
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(s.config.Interval) * time.Second)
	defer ticker.Stop()

	for {
		runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		if err := s.Sync(runCtx); err != nil {
			log.Printf("同步失败：%v", err)
		} else {
			log.Printf("本轮同步完成")
		}
		cancel()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
