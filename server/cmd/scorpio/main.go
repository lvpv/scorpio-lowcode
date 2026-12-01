package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/config"
	"github.com/lvpv/scorpio-lowcode/server/internal/httpapi"
	"github.com/lvpv/scorpio-lowcode/server/internal/schema"
	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置无效: %s", err)
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %s", err)
	}
	defer db.Close()
	if err := schema.Apply(db); err != nil {
		log.Fatalf("迁移失败: %s", err)
	}
	st := store.New(db)
	err = st.Bootstrap(context.Background(), cfg.BootstrapUsername, cfg.BootstrapPassword, time.Now().UTC(), cfg.BcryptCost)
	if errors.Is(err, store.ErrBootstrapCredentialsMissing) {
		log.Print("尚无平台管理者。未提供冷启动环境变量，因此没有创建初始管理者，也没有编造口令。")
	} else if err != nil {
		log.Fatalf("冷启动失败: %s", err)
	}
	dummy, err := secret.DummyPasswordHash(cfg.BcryptCost)
	if err != nil {
		log.Fatalf("初始化登录校验失败: %s", err)
	}
	server := &httpapi.Server{
		Store:      st,
		SessionTTL: cfg.SessionTTL,
		BcryptCost: cfg.BcryptCost,
		DummyHash:  dummy,
	}
	log.Printf("scorpio-lowcode 监听 %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
