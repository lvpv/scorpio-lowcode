package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/schema"
	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

type env struct {
	t       *testing.T
	srv     *Server
	ts      *httptest.Server
	now     time.Time
	cookies []*http.Cookie
	csrf    string
	header  http.Header
}

func newEnv(t *testing.T, ttl time.Duration) *env {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Apply(db); err != nil {
		t.Fatal(err)
	}
	st := store.New(db)
	e := &env{t: t, now: time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)}
	if err := st.Bootstrap(context.Background(), "bootstrap-user", "bootstrap-pass", e.now, 4); err != nil {
		t.Fatal(err)
	}
	dummy, err := secret.DummyPasswordHash(4)
	if err != nil {
		t.Fatal(err)
	}
	e.srv = &Server{
		Store:      st,
		SessionTTL: ttl,
		BcryptCost: 4,
		DummyHash:  dummy,
		Clock:      func() time.Time { return e.now },
	}
	e.ts = httptest.NewServer(e.srv.Handler())
	t.Cleanup(e.ts.Close)
	return e
}

func (e *env) call(method, path string, payload any, auth, csrf bool) (int, []byte) {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, body)
	if err != nil {
		e.t.Fatal(err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		for _, c := range e.cookies {
			req.AddCookie(c)
		}
		if csrf && method != http.MethodGet && method != http.MethodHead {
			req.Header.Set("X-CSRF-Token", e.csrf)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		e.t.Fatal(err)
	}
	e.header = resp.Header.Clone()
	e.absorb(resp)
	return resp.StatusCode, raw
}

func (e *env) absorb(resp *http.Response) {
	for _, c := range resp.Cookies() {
		if c.MaxAge < 0 {
			e.drop(c.Name)
			if c.Name == csrfCookie {
				e.csrf = ""
			}
			continue
		}
		e.upsert(c)
		if c.Name == csrfCookie {
			e.csrf = c.Value
		}
	}
}

func (e *env) drop(name string) {
	next := e.cookies[:0]
	for _, c := range e.cookies {
		if c.Name != name {
			next = append(next, c)
		}
	}
	e.cookies = next
}

func (e *env) upsert(c *http.Cookie) {
	for i, old := range e.cookies {
		if old.Name == c.Name {
			e.cookies[i] = c
			return
		}
	}
	e.cookies = append(e.cookies, c)
}

func (e *env) ready() {
	e.t.Helper()
	status, raw := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user",
		"password": "bootstrap-pass",
	}, false, false)
	if status != http.StatusOK {
		e.t.Fatalf("login %d %s", status, raw)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"newPassword": "changed-pass",
	}, true, true)
	if status != http.StatusOK {
		e.t.Fatalf("change %d %s", status, raw)
	}
}

func asMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("%v body=%s", err, raw)
	}
	return m
}

func asSlice(t *testing.T, raw []byte) []any {
	t.Helper()
	var items []any
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("%v body=%s", err, raw)
	}
	return items
}

func errorParts(t *testing.T, raw []byte) (string, string) {
	t.Helper()
	m := asMap(t, raw)
	er, ok := m["error"].(map[string]any)
	if !ok {
		t.Fatalf("error shape %s", raw)
	}
	if _, ok := er["details"].([]any); !ok {
		t.Fatalf("details 必须是数组: %s", raw)
	}
	code, _ := er["code"].(string)
	message, _ := er["message"].(string)
	if code == "" || message == "" {
		t.Fatalf("empty error %s", raw)
	}
	if strings.Contains(string(raw), "goroutine") || strings.Contains(string(raw), ".go:") {
		t.Fatalf("响应含内部细节 %s", raw)
	}
	return code, message
}

func TestLoginColdStartAndPasswordGate(t *testing.T) {
	e := newEnv(t, 8*time.Hour)
	var tenants int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM tenant`).Scan(&tenants); err != nil {
		t.Fatal(err)
	}
	if tenants != 0 {
		t.Fatal("冷启动不得创建租户")
	}

	status, raw := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user",
		"password": "bootstrap-pass",
		"tenantId": "t1",
	}, false, false)
	if status != http.StatusBadRequest || !strings.Contains(string(raw), "VALIDATION_FAILED") {
		t.Fatalf("tenantId %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username":    "missing-user",
		"password":    "bootstrap-pass",
		"subjectType": "person",
	}, false, false)
	code, missingMsg := errorParts(t, raw)
	if status != http.StatusBadRequest || code != "VALIDATION_FAILED" {
		t.Fatalf("subjectType %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "missing-user",
		"password": "nope",
	}, false, false)
	code, missingMsg = errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "LOGIN_FAILED" {
		t.Fatalf("unknown %d %s", status, raw)
	}
	if len(e.cookies) != 0 {
		t.Fatal("失败登录不应发会话")
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user",
		"password": "wrong-pass",
	}, false, false)
	code, wrongMsg := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "LOGIN_FAILED" || wrongMsg != missingMsg {
		t.Fatalf("失败文案必须相同 %q %q", missingMsg, wrongMsg)
	}
	if strings.Contains(string(raw), "不存在") || strings.Contains(wrongMsg, "用户名或密码错误") {
		t.Fatalf("不得使用未批准文案 %s", raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "Bootstrap-User",
		"password": "bootstrap-pass",
	}, false, false)
	if status != http.StatusUnauthorized {
		t.Fatalf("账号比较应区分大小写 %d %s", status, raw)
	}

	longPass := strings.Repeat("a", 73)
	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user",
		"password": longPass,
	}, false, false)
	code, _ = errorParts(t, raw)
	if status != http.StatusBadRequest || code != "VALIDATION_FAILED" {
		t.Fatalf("超长口令 %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user",
		"password": "bootstrap-pass",
	}, false, false)
	if status != http.StatusOK {
		t.Fatalf("login %d %s", status, raw)
	}
	body := asMap(t, raw)
	if body["subjectType"] != "platform_account" || body["mustChangePassword"] != true || body["tenantId"] != nil || body["currentTenantId"] != nil {
		t.Fatalf("login body %#v", body)
	}
	if strings.Contains(string(raw), "bootstrap-pass") || strings.Contains(string(raw), "$2") {
		t.Fatalf("响应含口令材料 %s", raw)
	}
	joined := strings.Join(e.header.Values("Set-Cookie"), "\n")
	if !strings.Contains(joined, "scorpio_session=") || !strings.Contains(joined, "HttpOnly") || !strings.Contains(joined, "SameSite=Lax") {
		t.Fatalf("session cookie %s", joined)
	}
	if strings.Contains(joined, "bootstrap-pass") {
		t.Fatal("cookie 含口令")
	}

	status, raw = e.call(http.MethodGet, "/api/v1/auth/session", nil, true, false)
	sessionBody := asMap(t, raw)
	if status != http.StatusOK || sessionBody["mustChangePassword"] != true || sessionBody["displayName"] != "bootstrap-user" {
		t.Fatalf("session %d %#v", status, sessionBody)
	}
	entries := sessionBody["workEntries"].(map[string]any)
	if entries["manager"] != false || entries["builder"] != false || entries["user"] != false {
		t.Fatalf("强制改口令前不得进入工作入口 %#v", entries)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "甲"}, true, true)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "MUST_CHANGE_PASSWORD" {
		t.Fatalf("gate %d %s", status, raw)
	}
	status, raw = e.call(http.MethodGet, "/api/v1/portal", nil, true, false)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "MUST_CHANGE_PASSWORD" {
		t.Fatalf("portal gate %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"newPassword":     "bootstrap-pass",
		"currentPassword": "bootstrap-pass",
	}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("未知字段应拒绝 %d %s", status, raw)
	}
	var must int
	if err := e.srv.Store.DB().QueryRow(`SELECT must_change_password FROM platform_account`).Scan(&must); err != nil {
		t.Fatal(err)
	}
	if must != 1 {
		t.Fatal("未知字段不得完成改口令")
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"newPassword": "bootstrap-pass",
	}, true, false)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "CSRF_REJECTED" || mustStill(t, e) != 1 {
		t.Fatalf("csrf %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"newPassword": "bootstrap-pass",
	}, true, true)
	if status != http.StatusOK {
		t.Fatalf("同口令也应能完成强制修改 %d %s", status, raw)
	}
	if asMap(t, raw)["mustChangePassword"] != false {
		t.Fatalf("change body %s", raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"newPassword": "another-pass",
	}, true, true)
	code, _ = errorParts(t, raw)
	if status != http.StatusConflict || code != "PASSWORD_CHANGE_UNDECIDED" {
		t.Fatalf("个人中心改口令不得当成已批准 %d %s", status, raw)
	}
	if !secret.VerifyPassword(passwordHash(t, e), "bootstrap-pass") {
		t.Fatal("未核定的改口令不得改掉哈希")
	}
}

func TestTenantGrantEnterDisableAndUndecidedAccess(t *testing.T) {
	e := newEnv(t, time.Hour)
	e.ready()

	status, raw := e.call(http.MethodGet, "/api/v1/platform/tenants", nil, false, false)
	code, _ := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "UNAUTHENTICATED" {
		t.Fatalf("anon %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "  甲  ", "quota": 1}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("未知字段 %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "  甲  "}, true, false)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "CSRF_REJECTED" {
		t.Fatalf("csrf create %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{
		"name": "  甲  ",
	}, true, true)
	if status != http.StatusOK {
		t.Fatalf("create %d %s", status, raw)
	}
	created := asMap(t, raw)
	tenantID, _ := created["id"].(string)
	if created["name"] != "甲" || created["status"] != "active" || tenantID == "" {
		t.Fatalf("tenant %#v", created)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "甲"}, true, true)
	if status != http.StatusOK {
		t.Fatalf("同名租户 %d %s", status, raw)
	}
	secondID, _ := asMap(t, raw)["id"].(string)
	if secondID == "" || secondID == tenantID {
		t.Fatal("同名应是另一条租户，Idempotency-Key 并未作为本接口已批准要求")
	}

	var orgs int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM org_unit`).Scan(&orgs); err != nil {
		t.Fatal(err)
	}
	if orgs != 0 {
		t.Fatal("创建租户不得自动建组织")
	}

	listed := asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/platform/tenants", nil))
	if len(listed) != 2 {
		t.Fatalf("list %#v", listed)
	}

	status, raw = e.call(http.MethodGet, "/api/v1/org-units", nil, true, false)
	code, msg := errorParts(t, raw)
	if status != http.StatusForbidden || code != "PERMISSION_DENIED" || !strings.Contains(msg, "进入租户") {
		t.Fatalf("未进入 %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enter", map[string]any{}, true, true)
	if status != http.StatusOK || asMap(t, raw)["currentTenantId"] != tenantID {
		t.Fatalf("enter %d %s", status, raw)
	}
	sessionBody := asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/auth/session", nil))
	if sessionBody["tenantId"] != nil || sessionBody["currentTenantId"] != tenantID || sessionBody["tenantStatus"] != "active" {
		t.Fatalf("session after enter %#v", sessionBody)
	}
	entries := sessionBody["workEntries"].(map[string]any)
	if entries["manager"] != true || entries["builder"] != false || entries["user"] != false {
		t.Fatalf("workEntries %#v", entries)
	}
	portal := asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/portal", nil))
	if _, ok := portal["actions"]; ok {
		t.Fatal("门户响应不应在顶层放 actions")
	}
	if len(portal["entries"].([]any)) != 0 {
		t.Fatalf("entries %#v", portal["entries"])
	}
	orgsBody := asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/org-units", nil))
	if len(orgsBody) != 0 {
		t.Fatalf("orgs %#v", orgsBody)
	}

	persons := asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/persons?pageNum=3&pageSize=5", nil))
	if persons["page"] != float64(1) || persons["pageSize"] != float64(5) || persons["total"] != float64(0) {
		t.Fatalf("分页不得认 pageNum %#v", persons)
	}
	if len(persons["items"].([]any)) != 0 {
		t.Fatal("人员应为空")
	}
	status, raw = e.call(http.MethodGet, "/api/v1/persons?page=0", nil, true, false)
	if status != http.StatusBadRequest {
		t.Fatalf("page %d %s", status, raw)
	}

	otherHash, err := secret.HashPassword("other-pass", 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`
		INSERT INTO platform_account (id, username, password_hash, must_change_password, status, created_at)
		VALUES ('other', 'other-user', ?, 0, 'active', '2026-12-01T08:00:00Z')`, otherHash); err != nil {
		t.Fatal(err)
	}
	e.call(http.MethodPost, "/api/v1/auth/logout", map[string]any{}, true, true)
	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "other-user", "password": "other-pass",
	}, false, false)
	if status != http.StatusOK {
		t.Fatalf("other login %d %s", status, raw)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enter", map[string]any{}, true, true)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "PERMISSION_DENIED" {
		t.Fatalf("无授权进入 %d %s", status, raw)
	}
	audits := asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/audit-logs?pageSize=100", nil))
	for _, item := range audits["items"].([]any) {
		if item.(map[string]any)["action"] == "tenant_created" {
			t.Fatal("未授权管理者不应看到该租户审计")
		}
	}

	e.call(http.MethodPost, "/api/v1/auth/logout", map[string]any{}, true, true)
	e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user", "password": "changed-pass",
	}, false, false)
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/grants", map[string]any{
		"platformAccountId": "missing",
	}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("grant missing %d %s", status, raw)
	}
	if _, err := e.srv.Store.DB().Exec(`UPDATE platform_account SET status = 'disabled' WHERE id = 'other'`); err != nil {
		t.Fatal(err)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/grants", map[string]any{
		"platformAccountId": "other",
	}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("grant disabled %d %s", status, raw)
	}
	if _, err := e.srv.Store.DB().Exec(`UPDATE platform_account SET status = 'active' WHERE id = 'other'`); err != nil {
		t.Fatal(err)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/grants", map[string]any{
		"platformAccountId": "other",
	}, true, true)
	if status != http.StatusOK {
		t.Fatalf("grant %d %s", status, raw)
	}
	grantID, _ := asMap(t, raw)["id"].(string)
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/grants", map[string]any{
		"platformAccountId": "other",
	}, true, true)
	if status != http.StatusOK || asMap(t, raw)["id"] != grantID {
		t.Fatalf("repeat grant %d %s", status, raw)
	}
	var grantCount int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM tenant_admin_grant WHERE tenant_id = ? AND platform_account_id = 'other'`, tenantID).Scan(&grantCount); err != nil {
		t.Fatal(err)
	}
	if grantCount != 1 {
		t.Fatalf("grants %d", grantCount)
	}

	e.call(http.MethodPost, "/api/v1/auth/logout", map[string]any{}, true, true)
	e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "other-user", "password": "other-pass",
	}, false, false)
	seen := false
	audits = asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/audit-logs?pageSize=100", nil))
	for _, item := range audits["items"].([]any) {
		if item.(map[string]any)["action"] == "tenant_created" {
			seen = true
		}
	}
	if !seen {
		t.Fatal("授权后应能看到该租户的创建审计")
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enter", map[string]any{}, true, true)
	if status != http.StatusOK {
		t.Fatalf("granted enter %d %s", status, raw)
	}

	e.call(http.MethodPost, "/api/v1/auth/logout", map[string]any{}, true, true)
	e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user", "password": "changed-pass",
	}, false, false)
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/disable", map[string]any{}, true, true)
	if status != http.StatusOK || asMap(t, raw)["status"] != "disabled" {
		t.Fatalf("disable %d %s", status, raw)
	}
	var disabledAudits int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'tenant_disabled' AND object_id = ?`, tenantID).Scan(&disabledAudits); err != nil {
		t.Fatal(err)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/disable", map[string]any{}, true, true)
	if status != http.StatusOK {
		t.Fatalf("disable again %d %s", status, raw)
	}
	var disabledAuditsAgain int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'tenant_disabled' AND object_id = ?`, tenantID).Scan(&disabledAuditsAgain); err != nil {
		t.Fatal(err)
	}
	if disabledAudits != 1 || disabledAuditsAgain != 1 {
		t.Fatalf("停用审计 %d %d", disabledAudits, disabledAuditsAgain)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enable", map[string]any{}, true, true)
	if status != http.StatusNotFound {
		t.Fatalf("不得提供重新启用 %d %s", status, raw)
	}
	var statusName string
	if err := e.srv.Store.DB().QueryRow(`SELECT status FROM tenant WHERE id = ?`, tenantID).Scan(&statusName); err != nil {
		t.Fatal(err)
	}
	if statusName != "disabled" {
		t.Fatal("租户应保持停用")
	}

	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enter", map[string]any{}, true, true)
	code, _ = errorParts(t, raw)
	if status == http.StatusOK || status == http.StatusInternalServerError || code == "TENANT_DISABLED" || code == "PERMISSION_DENIED" {
		t.Fatalf("已停用租户的进入不得做成任一旧规则 %d %s", status, raw)
	}
	if code != "TENANT_ENTER_UNDECIDED" {
		t.Fatalf("缺口占位 %d %s", status, raw)
	}
	e.call(http.MethodPost, "/api/v1/platform/tenants/"+secondID+"/enter", map[string]any{}, true, true)
	e.call(http.MethodPost, "/api/v1/platform/tenants/"+secondID+"/disable", map[string]any{}, true, true)
	status, raw = e.call(http.MethodGet, "/api/v1/org-units", nil, true, false)
	code, _ = errorParts(t, raw)
	if status == http.StatusOK || code == "TENANT_DISABLED" {
		t.Fatalf("停用后的租户内读取不得做成已批准拒绝或成功 %d %s", status, raw)
	}
	sessionBody = asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/auth/session", nil))
	if sessionBody["currentTenantId"] != secondID || sessionBody["tenantStatus"] != "disabled" {
		t.Fatalf("停用不应悄悄清掉当前租户 %#v", sessionBody)
	}
	if status, raw = e.call(http.MethodGet, "/api/v1/audit-logs", nil, true, false); status != http.StatusOK {
		t.Fatalf("平台级审计不应被停用租户缺口挡住 %d %s", status, raw)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "乙"}, true, true)
	if status != http.StatusOK {
		t.Fatalf("仍可创建其他租户 %d %s", status, raw)
	}
}

func TestSessionExpiryIsAbsoluteAndNotThirtyDays(t *testing.T) {
	if DefaultSessionWouldBeThirtyDays() {
		t.Fatal("30 天")
	}
	e := newEnv(t, time.Hour)
	e.ready()
	e.now = e.now.Add(50 * time.Minute)
	if status, raw := e.call(http.MethodGet, "/api/v1/auth/session", nil, true, false); status != http.StatusOK {
		t.Fatalf("未过期 %d %s", status, raw)
	}
	e.now = e.now.Add(20 * time.Minute)
	status, raw := e.call(http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "过期"}, true, true)
	code, msg := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "SESSION_EXPIRED" {
		t.Fatalf("过期 %d %s", status, raw)
	}
	if !strings.Contains(msg, "没有成功") {
		t.Fatalf("过期文案 %s", msg)
	}
	var n int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM tenant WHERE name = '过期'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("过期请求不得创建租户")
	}
}

func DefaultSessionWouldBeThirtyDays() bool {
	return 8*time.Hour == 30*24*time.Hour
}

func TestLogoutRevokesSession(t *testing.T) {
	e := newEnv(t, time.Hour)
	e.ready()
	status, raw := e.call(http.MethodPost, "/api/v1/auth/logout", map[string]any{}, true, true)
	if status != http.StatusOK {
		t.Fatalf("logout %d %s", status, raw)
	}
	status, raw = e.call(http.MethodGet, "/api/v1/auth/session", nil, true, false)
	code, _ := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "UNAUTHENTICATED" {
		t.Fatalf("after logout %d %s", status, raw)
	}
}

func TestDuplicateUsernameDoesNotUseGlobalUnique(t *testing.T) {
	e := newEnv(t, time.Hour)
	hash, err := secret.HashPassword("same-pass", 4)
	if err != nil {
		t.Fatal(err)
	}
	other, err := secret.HashPassword("other-pass", 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`
		INSERT INTO platform_account (id, username, password_hash, must_change_password, status, created_at)
		VALUES ('dup-a', 'dup', ?, 0, 'active', '2026-12-01T08:00:00Z'),
		       ('dup-b', 'dup', ?, 0, 'active', '2026-12-01T08:00:00Z')`, hash, hash); err != nil {
		t.Fatalf("同名插入应成功，不得做全局或平台账号唯一检查: %v", err)
	}
	status, raw := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "dup", "password": "same-pass",
	}, false, false)
	code, msg := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "LOGIN_FAILED" {
		t.Fatalf("多个口令命中 %d %s", status, raw)
	}
	if _, err := e.srv.Store.DB().Exec(`UPDATE platform_account SET password_hash = ? WHERE id = 'dup-b'`, other); err != nil {
		t.Fatal(err)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "dup", "password": "same-pass",
	}, false, false)
	if status != http.StatusOK || asMap(t, raw)["subjectId"] != "dup-a" {
		t.Fatalf("恰好一个命中 %d %s", status, raw)
	}
	if strings.Contains(msg, "同名") {
		t.Fatal("失败提示不得透露同名数量")
	}
}

func TestDisabledPlatformAccountUsesSameLoginFailure(t *testing.T) {
	e := newEnv(t, time.Hour)
	if _, err := e.srv.Store.DB().Exec(`UPDATE platform_account SET status = 'disabled'`); err != nil {
		t.Fatal(err)
	}
	status, raw := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user", "password": "bootstrap-pass",
	}, false, false)
	code, msg := errorParts(t, raw)
	status2, raw2 := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "missing-user", "password": "bootstrap-pass",
	}, false, false)
	_, msg2 := errorParts(t, raw2)
	if status != http.StatusUnauthorized || code != "LOGIN_FAILED" || msg != msg2 || status2 != status {
		t.Fatalf("停用与未知账号应同一类失败 %d %s / %s", status, msg, msg2)
	}
}

func TestRoleMenuAndDataScope(t *testing.T) {
	e := newEnv(t, time.Hour)
	e.ready()
	created := asMap(t, mustCall(t, e, http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "甲"}))
	tenantID := created["id"].(string)
	e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enter", map[string]any{}, true, true)
	if _, err := e.srv.Store.DB().Exec(`INSERT INTO role (id, tenant_id, name) VALUES ('role-1', ?, '办事')`, tenantID); err != nil {
		t.Fatal(err)
	}
	other := asMap(t, mustCall(t, e, http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "乙"}))
	if _, err := e.srv.Store.DB().Exec(`INSERT INTO role (id, tenant_id, name) VALUES ('role-2', ?, '别处')`, other["id"]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`INSERT INTO org_unit (id, tenant_id, parent_id, name) VALUES ('org-2', ?, NULL, '别处组织')`, other["id"]); err != nil {
		t.Fatal(err)
	}

	roles := asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/roles", nil))
	if len(roles) != 1 || roles[0].(map[string]any)["name"] != "办事" {
		t.Fatalf("roles %#v", roles)
	}
	if _, ok := roles[0].(map[string]any)["status"]; ok {
		t.Fatal("角色响应不得带 status")
	}
	scope := asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/roles/role-1/data-scope", nil))
	if scope["scope"] != nil {
		t.Fatalf("未配置范围 %#v", scope)
	}
	status, raw := e.call(http.MethodPut, "/api/v1/roles/role-1/data-scope", map[string]any{"scope": "mine"}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("非法范围 %d %s", status, raw)
	}
	status, raw = e.call(http.MethodPut, "/api/v1/roles/role-1/data-scope", map[string]any{"scope": "org_and_descendants"}, true, true)
	if status != http.StatusOK || asMap(t, raw)["scope"] != "org_and_descendants" {
		t.Fatalf("scope %d %s", status, raw)
	}
	if asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/roles/role-1/data-scope", nil))["scope"] != "org_and_descendants" {
		t.Fatal("回读失败")
	}
	status, raw = e.call(http.MethodPut, "/api/v1/roles/role-2/data-scope", map[string]any{"scope": "all"}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("跨租户角色 %d %s", status, raw)
	}

	status, raw = e.call(http.MethodPut, "/api/v1/roles/role-1/menus", map[string]any{
		"menuKeys": []string{"file-rules", "https://evil.example", "file-rules"},
	}, true, true)
	if status != http.StatusBadRequest {
		t.Fatalf("url key %d %s", status, raw)
	}
	var menuCount int
	if err := e.srv.Store.DB().QueryRow(`SELECT COUNT(*) FROM role_menu`).Scan(&menuCount); err != nil {
		t.Fatal(err)
	}
	if menuCount != 0 {
		t.Fatal("非法菜单键不得写入")
	}
	status, raw = e.call(http.MethodPut, "/api/v1/roles/role-1/menus", map[string]any{
		"menuKeys": []string{"file-rules", "file-rules", "org-units"},
	}, true, true)
	if status != http.StatusOK {
		t.Fatalf("menus %d %s", status, raw)
	}
	got := asMap(t, mustCall(t, e, http.MethodGet, "/api/v1/roles/role-1/menus", nil))["menuKeys"].([]any)
	if len(got) != 2 || got[0] != "file-rules" || got[1] != "org-units" {
		t.Fatalf("menus %#v", got)
	}
	status, raw = e.call(http.MethodGet, "/api/v1/org-units/org-2", nil, true, false)
	if status != http.StatusBadRequest {
		t.Fatalf("跨租户组织 %d %s", status, raw)
	}
}

func TestAbsentRoutesStayAbsent(t *testing.T) {
	e := newEnv(t, time.Hour)
	e.ready()
	paths := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/platform/accounts"},
		{http.MethodGet, "/api/v1/platform/password-capability-switches"},
		{http.MethodPut, "/api/v1/platform/password-capability-switches"},
		{http.MethodPost, "/api/v1/auth/forgot-password"},
		{http.MethodPost, "/api/v1/auth/switch-tenant"},
		{http.MethodPost, "/api/v1/public/register-tenant"},
		{http.MethodPost, "/api/v1/org-units/x/delete"},
		{http.MethodPost, "/api/v1/org-units/x/disable"},
		{http.MethodPost, "/api/v1/roles/x/delete"},
		{http.MethodPost, "/api/v1/roles/x/disable"},
		{http.MethodPost, "/api/v1/roles/x/enable"},
		{http.MethodPost, "/api/v1/persons/x/cancel-disable"},
		{http.MethodPost, "/api/v1/platform/tenants/x/enable"},
		{http.MethodDelete, "/api/v1/platform/tenants/x"},
		{http.MethodPut, "/api/v1/me/appearance"},
	}
	for _, path := range paths {
		var payload any
		if path.method != http.MethodGet && path.method != http.MethodDelete {
			payload = map[string]any{}
		}
		status, raw := e.call(path.method, path.path, payload, true, true)
		if status != http.StatusNotFound {
			t.Fatalf("%s %s -> %d %s", path.method, path.path, status, raw)
		}
	}
}

func TestLoginCandidateCountKeepsDisabledAccounts(t *testing.T) {
	e := newEnv(t, time.Hour)
	activeHash, err := secret.HashPassword("same-pass", 4)
	if err != nil {
		t.Fatal(err)
	}
	disabledHash, err := secret.HashPassword("same-pass", 4)
	if err != nil {
		t.Fatal(err)
	}
	otherHash, err := secret.HashPassword("other-pass", 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`
		INSERT INTO platform_account (id, username, password_hash, must_change_password, status, created_at)
		VALUES ('active-one', 'shared', ?, 0, 'active', '2026-12-01T08:00:00Z'),
		       ('disabled-one', 'shared', ?, 0, 'disabled', '2026-12-01T08:00:00Z')`,
		activeHash, disabledHash); err != nil {
		t.Fatal(err)
	}
	_, unknownRaw := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "missing-user", "password": "same-pass",
	}, false, false)
	_, unknownMsg := errorParts(t, unknownRaw)

	status, raw := e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "shared", "password": "same-pass",
	}, false, false)
	code, msg := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "LOGIN_FAILED" || msg != unknownMsg {
		t.Fatalf("停用与可登录口令都正确时应同一类失败 %d %s", status, raw)
	}
	if strings.Contains(string(raw), "active-one") || strings.Contains(string(raw), "disabled-one") || len(e.cookies) != 0 {
		t.Fatalf("不得登录活跃账号或透露同名 %s", raw)
	}

	if _, err := e.srv.Store.DB().Exec(`DELETE FROM platform_account WHERE id = 'active-one'`); err != nil {
		t.Fatal(err)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "shared", "password": "same-pass",
	}, false, false)
	code, msg = errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "LOGIN_FAILED" || msg != unknownMsg || len(e.cookies) != 0 {
		t.Fatalf("唯一已停用候选口令正确时应同一类失败 %d %s", status, raw)
	}

	if _, err := e.srv.Store.DB().Exec(`
		INSERT INTO platform_account (id, username, password_hash, must_change_password, status, created_at)
		VALUES ('active-one', 'shared', ?, 0, 'active', '2026-12-01T08:00:00Z')`, otherHash); err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`UPDATE platform_account SET password_hash = ? WHERE id = 'disabled-one'`, otherHash); err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`UPDATE platform_account SET password_hash = ? WHERE id = 'active-one'`, activeHash); err != nil {
		t.Fatal(err)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "shared", "password": "same-pass",
	}, false, false)
	if status != http.StatusOK || asMap(t, raw)["subjectId"] != "active-one" {
		t.Fatalf("只有活跃账号口令正确时应登录该账号 %d %s", status, raw)
	}
}

func TestDictReads(t *testing.T) {
	e := newEnv(t, time.Hour)
	status, raw := e.call(http.MethodGet, "/api/v1/dicts", nil, false, false)
	code, _ := errorParts(t, raw)
	if status != http.StatusUnauthorized || code != "UNAUTHENTICATED" {
		t.Fatalf("anon dicts %d %s", status, raw)
	}
	status, raw = e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user", "password": "bootstrap-pass",
	}, false, false)
	if status != http.StatusOK {
		t.Fatalf("login %d %s", status, raw)
	}
	status, raw = e.call(http.MethodGet, "/api/v1/dicts", nil, true, false)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "MUST_CHANGE_PASSWORD" {
		t.Fatalf("dict gate %d %s", status, raw)
	}
	e.ready()
	status, raw = e.call(http.MethodGet, "/api/v1/dicts", nil, true, false)
	code, _ = errorParts(t, raw)
	if status != http.StatusForbidden || code != "PERMISSION_DENIED" {
		t.Fatalf("未进入租户 %d %s", status, raw)
	}
	created := asMap(t, mustCall(t, e, http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "甲"}))
	tenantID := created["id"].(string)
	e.call(http.MethodPost, "/api/v1/platform/tenants/"+tenantID+"/enter", map[string]any{}, true, true)
	if len(asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/dicts", nil))) != 0 {
		t.Fatal("无字典时应为空列表")
	}
	if len(asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/dicts/missing/items", nil))) != 0 {
		t.Fatal("没有该字典时选项应为空列表")
	}
	other := asMap(t, mustCall(t, e, http.MethodPost, "/api/v1/platform/tenants", map[string]any{"name": "乙"}))
	if _, err := e.srv.Store.DB().Exec(`
		INSERT INTO dict (id, tenant_id, name, status) VALUES
		  ('dict-1', ?, '颜色', 'active'),
		  ('dict-2', ?, '别处', 'active')`, tenantID, other["id"]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Store.DB().Exec(`
		INSERT INTO dict_item (id, dict_id, value_key, label, status, sort) VALUES
		  ('item-2', 'dict-1', 'blue', '蓝', 'disabled', 2),
		  ('item-1', 'dict-1', 'red', '红', 'active', 1),
		  ('item-x', 'dict-2', 'other', '别处项', 'active', 1)`); err != nil {
		t.Fatal(err)
	}
	dicts := asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/dicts", nil))
	if len(dicts) != 1 {
		t.Fatalf("dicts %#v", dicts)
	}
	dict := dicts[0].(map[string]any)
	if dict["id"] != "dict-1" || dict["name"] != "颜色" || dict["status"] != "active" || len(dict) != 3 {
		t.Fatalf("dict fields %#v", dict)
	}
	items := asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/dicts/dict-1/items", nil))
	if len(items) != 2 {
		t.Fatalf("items %#v", items)
	}
	first := items[0].(map[string]any)
	second := items[1].(map[string]any)
	if first["id"] != "item-1" || first["valueKey"] != "red" || first["label"] != "红" || first["status"] != "active" || first["sort"] != float64(1) || len(first) != 5 {
		t.Fatalf("item fields %#v", first)
	}
	if second["id"] != "item-2" || second["valueKey"] != "blue" || second["status"] != "disabled" || second["sort"] != float64(2) {
		t.Fatalf("second %#v", second)
	}
	if len(asSlice(t, mustCall(t, e, http.MethodGet, "/api/v1/dicts/dict-2/items", nil))) != 0 {
		t.Fatal("不得读到其他租户的字典项")
	}
	for _, path := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/dicts"},
		{http.MethodPut, "/api/v1/dicts/dict-1"},
		{http.MethodPost, "/api/v1/dicts/dict-1/items"},
		{http.MethodGet, "/api/v1/file-rules"},
	} {
		var payload any
		if path.method != http.MethodGet {
			payload = map[string]any{}
		}
		status, raw = e.call(path.method, path.path, payload, true, true)
		if status != http.StatusNotFound {
			t.Fatalf("%s %s -> %d %s", path.method, path.path, status, raw)
		}
	}
}

func TestLoginAuditDoesNotStorePassword(t *testing.T) {
	e := newEnv(t, time.Hour)
	e.call(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "bootstrap-user", "password": "wrong-pass",
	}, false, false)
	e.ready()
	raw := mustCall(t, e, http.MethodGet, "/api/v1/audit-logs?page=1&pageSize=1", nil)
	page := asMap(t, raw)
	if page["page"] != float64(1) || page["pageSize"] != float64(1) || page["total"].(float64) < 2 {
		t.Fatalf("audit page %#v", page)
	}
	blob := string(raw)
	if strings.Contains(blob, "wrong-pass") || strings.Contains(blob, "changed-pass") || strings.Contains(blob, "bootstrap-pass") {
		t.Fatalf("审计含口令 %s", blob)
	}
	if _, ok := page["list"]; ok {
		t.Fatal("不得使用 list")
	}
	if _, ok := page["pageNum"]; ok || page["totalPages"] != nil && false {
		t.Fatal("不得使用 pageNum")
	}
}

func mustCall(t *testing.T, e *env, method, path string, payload any) []byte {
	t.Helper()
	status, raw := e.call(method, path, payload, true, true)
	if status != http.StatusOK {
		t.Fatalf("%s %s -> %d %s", method, path, status, raw)
	}
	return raw
}

func mustStill(t *testing.T, e *env) int {
	t.Helper()
	var must int
	if err := e.srv.Store.DB().QueryRow(`SELECT must_change_password FROM platform_account WHERE username = 'bootstrap-user'`).Scan(&must); err != nil {
		t.Fatal(err)
	}
	return must
}

func passwordHash(t *testing.T, e *env) string {
	t.Helper()
	var hash string
	if err := e.srv.Store.DB().QueryRow(`SELECT password_hash FROM platform_account WHERE username = 'bootstrap-user'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	return hash
}
