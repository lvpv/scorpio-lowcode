package httpapi

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

func (s *Server) handleCreateTenant(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, true, false)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !s.readJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		s.validation(w, "请填写租户名称。")
		return
	}
	if utf8.RuneCountInString(name) > 200 {
		s.validation(w, "租户名称过长。")
		return
	}
	item, err := s.Store.CreateTenant(r.Context(), pri.account.ID, name, s.now().Format(time.RFC3339Nano))
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tenantJSON(item))
}

func (s *Server) handleListTenants(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, false, false)
	if !ok {
		return
	}
	items, err := s.Store.ListTenants(r.Context(), pri.account.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	out := []any{}
	for _, item := range items {
		out = append(out, tenantJSON(item))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDisableTenant(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, true, false)
	if !ok {
		return
	}
	item, err := s.Store.DisableTenant(r.Context(), pri.account.ID, r.PathValue("tenantId"), s.now().Format(time.RFC3339Nano))
	if err == store.ErrNotAllowed {
		s.permission(w)
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tenantJSON(item))
}

func (s *Server) handleEnterTenant(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, true, false)
	if !ok {
		return
	}
	tenantID := r.PathValue("tenantId")
	err := s.Store.EnterTenant(r.Context(), pri.account.ID, pri.session.IDHash, tenantID, s.now().Format(time.RFC3339Nano))
	if err == store.ErrNotAllowed {
		s.permission(w)
		return
	}
	if err == store.ErrDisabledTenantUndecided {
		s.tenantEnterUndecided(w)
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"currentTenantId": tenantID,
		"tenantStatus":    "active",
	})
}

func (s *Server) handleGrantTenant(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, true, false)
	if !ok {
		return
	}
	var body struct {
		PlatformAccountID string `json:"platformAccountId"`
	}
	if !s.readJSON(w, r, &body) {
		return
	}
	if body.PlatformAccountID == "" {
		s.validation(w, "请指定平台管理者。")
		return
	}
	grant, err := s.Store.GrantTenantAdmin(
		r.Context(), pri.account.ID, r.PathValue("tenantId"), body.PlatformAccountID, s.now().Format(time.RFC3339Nano),
	)
	if err == store.ErrNotAllowed {
		s.permission(w)
		return
	}
	if err == store.ErrNotFound {
		s.validation(w, "只能把管理授权授给已经存在且可以登录的平台管理者。")
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":                grant.ID,
		"tenantId":          grant.TenantID,
		"platformAccountId": grant.PlatformAccountID,
	})
}
