package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJSONAndCommandLineOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aliyun.json")
	content := `{
		"access_key_id": "file-id",
		"access_key_secret": "file-secret",
		"domain": "example.com",
		"interface": "eth0",
		"ttl": 300,
		"ipv6_enabled": false
	}`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load([]string{"-config=" + path, "-interface=pppoe-wan", "-ttl=60"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interface != "pppoe-wan" || cfg.TTL != 60 {
		t.Fatalf("command line override not applied: %#v", cfg)
	}
	if cfg.Domain != "example.com" || cfg.IPv6Enabled {
		t.Fatalf("JSON configuration not loaded: %#v", cfg)
	}
	if cfg.Interval != 600 || !cfg.IPv4Enabled {
		t.Fatalf("defaults not retained: %#v", cfg)
	}
}

func TestLoadCommandLineOnly(t *testing.T) {
	cfg, err := Load([]string{
		"-access-key-id=test-id",
		"-access-key-secret=test-secret",
		"-domain=example.com",
		"-interface=pppoe-wan",
		"-ttl=60",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TTL != 60 || cfg.Interface != "pppoe-wan" {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}

func TestLoadUnderscoreCommandLineAliases(t *testing.T) {
	cfg, err := Load([]string{
		"-access_key_id=test-id",
		"-access_key_secret=test-secret",
		"-domain=example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AccessKeyID != "test-id" || cfg.AccessKeySecret != "test-secret" {
		t.Fatalf("underscore aliases not applied: %#v", cfg)
	}
}

func TestLoadVersion(t *testing.T) {
	cfg, err := Load([]string{"-version"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Version {
		t.Fatal("version flag was not recognized")
	}
}
