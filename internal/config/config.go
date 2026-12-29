package config

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const defaultEndpoint = "alidns.cn-hangzhou.aliyuncs.com"

// Config 保存 DDNS 服务配置，同时作为 JSON 配置文件的数据结构。
type Config struct {
	Enabled         bool   `json:"enabled"`
	Interval        int    `json:"interval"`
	Interface       string `json:"interface"`
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	Endpoint        string `json:"endpoint"`
	Domain          string `json:"domain"`
	RR              string `json:"rr"`
	Line            string `json:"line"`
	TTL             int    `json:"ttl"`
	IPv4Enabled     bool   `json:"ipv4_enabled"`
	IPv6Enabled     bool   `json:"ipv6_enabled"`
	Version         bool   `json:"-"`
}

// Load 按默认值、JSON 配置文件、命令行参数的顺序合并配置。
// 命令行中显式传入的参数优先级最高。
func Load(args []string) (Config, error) {
	cfg := Config{
		Enabled:     true,
		Interval:    600,
		Interface:   "pppoe-wan",
		Endpoint:    defaultEndpoint,
		RR:          "@",
		Line:        "default",
		TTL:         600,
		IPv4Enabled: true,
		IPv6Enabled: true,
	}

	fs := flag.NewFlagSet("aliyun-ddns", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	configPath := fs.String("config", "", "JSON 配置文件路径")
	enabled := fs.Bool("enabled", false, "是否启用服务")
	interval := fs.Int("interval", -1, "检测间隔，单位秒")
	interfaceName := fs.String("interface", "", "WAN 网络接口名称")
	var accessKeyID string
	var accessKeySecret string
	fs.StringVar(&accessKeyID, "access-key-id", "", "阿里云 AccessKey ID（兼容 access_key_id）")
	fs.StringVar(&accessKeyID, "access_key_id", "", "阿里云 AccessKey ID（下划线别名）")
	fs.StringVar(&accessKeySecret, "access-key-secret", "", "阿里云 AccessKey Secret（兼容 access_key_secret）")
	fs.StringVar(&accessKeySecret, "access_key_secret", "", "阿里云 AccessKey Secret（下划线别名）")
	version := fs.Bool("version", false, "显示版本信息")
	endpoint := fs.String("endpoint", "", "阿里云 DNS API Endpoint")
	domain := fs.String("domain", "", "主域名")
	rr := fs.String("rr", "", "主机记录，例如 @ 或 www")
	line := fs.String("line", "", "解析线路")
	ttl := fs.Int("ttl", -1, "DNS TTL，单位秒")
	ipv4Enabled := fs.Bool("ipv4-enabled", false, "是否启用 IPv4 A 记录")
	ipv6Enabled := fs.Bool("ipv6-enabled", false, "是否启用 IPv6 AAAA 记录")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("不支持的位置参数: %s", strings.Join(fs.Args(), " "))
	}
	if *version {
		cfg.Version = true
		return cfg, nil
	}

	// 配置文件采用 JSON 格式；解码到默认配置上，未填写字段保留默认值。
	if *configPath != "" {
		file, err := os.Open(*configPath)
		if err != nil {
			return Config{}, fmt.Errorf("打开配置文件 %s: %w", *configPath, err)
		}
		defer file.Close()

		decoder := json.NewDecoder(file)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&cfg); err != nil {
			return Config{}, fmt.Errorf("解析 JSON 配置文件: %w", err)
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			if err == nil {
				return Config{}, fmt.Errorf("配置文件只能包含一个 JSON 对象")
			}
			return Config{}, fmt.Errorf("读取配置文件结尾: %w", err)
		}
	}

	// 只覆盖用户实际传入的命令行参数，避免默认值覆盖配置文件。
	fs.Visit(func(item *flag.Flag) {
		switch item.Name {
		case "enabled":
			cfg.Enabled = *enabled
		case "interval":
			cfg.Interval = *interval
		case "interface":
			cfg.Interface = *interfaceName
		case "access-key-id", "access_key_id":
			cfg.AccessKeyID = accessKeyID
		case "access-key-secret", "access_key_secret":
			cfg.AccessKeySecret = accessKeySecret
		case "endpoint":
			cfg.Endpoint = *endpoint
		case "domain":
			cfg.Domain = *domain
		case "rr":
			cfg.RR = *rr
		case "line":
			cfg.Line = *line
		case "ttl":
			cfg.TTL = *ttl
		case "ipv4-enabled":
			cfg.IPv4Enabled = *ipv4Enabled
		case "ipv6-enabled":
			cfg.IPv6Enabled = *ipv6Enabled
		}
	})

	if cfg.Interval < 30 {
		return Config{}, fmt.Errorf("interval 必须大于等于 30 秒")
	}
	if cfg.TTL < 1 {
		return Config{}, fmt.Errorf("ttl 必须大于 0")
	}
	if strings.TrimSpace(cfg.Interface) == "" {
		return Config{}, fmt.Errorf("网络接口名称不能为空")
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return Config{}, fmt.Errorf("阿里云 API endpoint 不能为空")
	}
	if cfg.Enabled {
		if cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" || cfg.Domain == "" {
			return Config{}, fmt.Errorf("请配置 access_key_id、access_key_secret 和 domain")
		}
		if !cfg.IPv4Enabled && !cfg.IPv6Enabled {
			return Config{}, fmt.Errorf("IPv4 和 IPv6 至少需要启用一项")
		}
	}

	return cfg, nil
}
