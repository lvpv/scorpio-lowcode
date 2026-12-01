package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/schema"
	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

func TestBootstrapCreatesOnlyTheFirstManagerAndNoTenant(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Apply(db); err != nil {
		t.Fatal(err)
	}
	st := store.New(db)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if err := st.Bootstrap(context.Background(), "", "", now, 4); !errors.Is(err, store.ErrBootstrapCredentialsMissing) {
		t.Fatalf("missing credentials: %v", err)
	}
	var accounts int
	if err := db.QueryRow(`SELECT COUNT(*) FROM platform_account`).Scan(&accounts); err != nil {
		t.Fatal(err)
	}
	if accounts != 0 {
		t.Fatalf("accounts %d", accounts)
	}
	if err := st.Bootstrap(context.Background(), "first", "first-pass", now, 4); err != nil {
		t.Fatal(err)
	}
	if err := st.Bootstrap(context.Background(), "second", "second-pass", now, 4); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM platform_account`).Scan(&accounts); err != nil {
		t.Fatal(err)
	}
	if accounts != 1 {
		t.Fatalf("accounts %d", accounts)
	}
	var tenants int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tenant`).Scan(&tenants); err != nil {
		t.Fatal(err)
	}
	if tenants != 0 {
		t.Fatalf("tenants %d", tenants)
	}
	var username, hash string
	var must int
	if err := db.QueryRow(`SELECT username, password_hash, must_change_password FROM platform_account`).Scan(&username, &hash, &must); err != nil {
		t.Fatal(err)
	}
	if username != "first" || must != 1 {
		t.Fatalf("username %s must %d", username, must)
	}
	if !secret.VerifyPassword(hash, "first-pass") || strings.Contains(hash, "first-pass") {
		t.Fatal("口令必须以哈希保存")
	}
}
