package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	// DefaultSessionTTL 是运维缺省，不是已批准的产品数字。
	// 正式 18 / 19 的 O-1 允许实现自选固定策略，同时禁止把 30 天缺省交给实现。
	DefaultSessionTTL = 8 * time.Hour

	thirtyDaySeconds = 30 * 24 * 60 * 60
)

type Config struct {
	Addr              string
	DBPath            string
	BootstrapUsername string
	BootstrapPassword string
	SessionTTL        time.Duration
	BcryptCost        int
}

func Load() (Config, error) {
	cfg := Config{
		Addr:              getenv("SCORPIO_HTTP_ADDR", ":8080"),
		DBPath:            getenv("SCORPIO_DB_PATH", "data/scorpio.db"),
		BootstrapUsername: os.Getenv("SCORPIO_BOOTSTRAP_USERNAME"),
		BootstrapPassword: os.Getenv("SCORPIO_BOOTSTRAP_PASSWORD"),
		SessionTTL:        DefaultSessionTTL,
		BcryptCost:        12,
	}
	if raw := os.Getenv("SCORPIO_SESSION_TTL_SECONDS"); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds <= 0 {
			return Config{}, fmt.Errorf("SCORPIO_SESSION_TTL_SECONDS 必须是正整数")
		}
		if seconds == thirtyDaySeconds {
			return Config{}, fmt.Errorf("拒绝把 30 天用作会话时长")
		}
		cfg.SessionTTL = time.Duration(seconds) * time.Second
	}
	if raw := os.Getenv("SCORPIO_BCRYPT_COST"); raw != "" {
		cost, err := strconv.Atoi(raw)
		if err != nil || cost < 10 || cost > 14 {
			return Config{}, fmt.Errorf("SCORPIO_BCRYPT_COST 只接受 10 到 14，这是存储组件参数，不是口令复杂度产品规则")
		}
		cfg.BcryptCost = cost
	}
	if cfg.SessionTTL == 30*24*time.Hour {
		return Config{}, fmt.Errorf("拒绝把 30 天用作会话时长")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
