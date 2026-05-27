package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	MasterToken string
	PanelUser   string
	PanelPass   string
	ListenAddr  string
	DBPath      string
}

func Load() *Config {
	return &Config{
		MasterToken: env("MASTER_TOKEN", "admin1234"),
		PanelUser:   env("PANEL_USER", "admin"),
		PanelPass:   env("PANEL_PASS", "admin1234"),
		ListenAddr:  normalizeAddr(env("LISTEN_ADDR", ":8080")),
		DBPath:      env("DB_PATH", "./data/panel.db"),
	}
}

// normalizeAddr اگه فقط پورت داده شده (مثل "8080") کولون جلوش اضافه می‌کنه
func normalizeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if !strings.Contains(addr, ":") {
		return fmt.Sprintf(":%s", addr)
	}
	return addr
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
