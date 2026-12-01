package config

import (
	"strconv"
	"testing"
	"time"
)

func TestDefaultSessionTTLIsNotThirtyDays(t *testing.T) {
	if DefaultSessionTTL == 30*24*time.Hour {
		t.Fatal("缺省会话时长不得是 30 天")
	}
	if DefaultSessionTTL != 8*time.Hour {
		t.Fatalf("运维缺省应为 8 小时，实际 %s", DefaultSessionTTL)
	}
}

func TestLoadUsesOperationalTTLAndRejectsThirtyDays(t *testing.T) {
	t.Setenv("SCORPIO_SESSION_TTL_SECONDS", "")
	t.Setenv("SCORPIO_BCRYPT_COST", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SessionTTL != DefaultSessionTTL {
		t.Fatalf("got %s", cfg.SessionTTL)
	}

	t.Setenv("SCORPIO_SESSION_TTL_SECONDS", strconv.Itoa(30*24*60*60))
	if _, err := Load(); err == nil {
		t.Fatal("30 天会话时长应被拒绝")
	}

	t.Setenv("SCORPIO_SESSION_TTL_SECONDS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("非正数应被拒绝")
	}
}
