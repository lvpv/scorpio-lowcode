package schema_test

import (
	"path/filepath"
	"testing"

	"github.com/lvpv/scorpio-lowcode/server/internal/schema"
	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

func TestApplyIsRepeatableAndEnforcesForeignKeys(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Apply(db); err != nil {
		t.Fatal(err)
	}
	if err := schema.Apply(db); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migration`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("migration rows %d", n)
	}
	_, err = db.Exec(`INSERT INTO tenant_admin_grant (
		id, tenant_id, platform_account_id, granted_by_platform_account_id, granted_at
	) VALUES ('g', 'missing', 'missing', 'missing', '2026-12-01T00:00:00Z')`)
	if err == nil {
		t.Fatal("外键未生效")
	}
}

func TestNoGlobalUserTablesOrUsernameUnique(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Apply(db); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name IN (
		'person', 'person_identity', 'tenant_membership', 'id_user', 'sys_tenant_member'
	)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		var name string
		_ = rows.Scan(&name)
		t.Fatalf("不应创建 %s", name)
	}
	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'platform_account'`).Scan(&tableSQL); err != nil {
		t.Fatal(err)
	}
	if containsUniqueUsername(tableSQL) {
		t.Fatalf("平台账号表不应声明用户名唯一: %s", tableSQL)
	}
	indexRows, err := db.Query(`SELECT sql FROM sqlite_master WHERE type = 'index' AND tbl_name = 'platform_account' AND sql IS NOT NULL`)
	if err != nil {
		t.Fatal(err)
	}
	defer indexRows.Close()
	for indexRows.Next() {
		var indexSQL string
		if err := indexRows.Scan(&indexSQL); err != nil {
			t.Fatal(err)
		}
		if containsUniqueUsername(indexSQL) {
			t.Fatalf("用户名索引不应唯一: %s", indexSQL)
		}
	}
}

func containsUniqueUsername(sql string) bool {
	lower := sql
	hasUser := false
	hasUnique := false
	for i := 0; i+7 <= len(lower); i++ {
		if lower[i:i+7] == "UNIQUE" || lower[i:i+6] == "unique" {
			hasUnique = true
		}
	}
	if len(lower) >= 8 {
		for i := 0; i+8 <= len(lower); i++ {
			part := lower[i : i+8]
			if part == "username" || part == "USERNAME" {
				hasUser = true
			}
		}
	}
	return hasUser && hasUnique
}
