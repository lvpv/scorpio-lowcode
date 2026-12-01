package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

func (s *Server) handleListOrgUnits(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	items, err := s.Store.ListOrgUnits(r.Context(), tenantID)
	if err != nil {
		s.internal(w, err)
		return
	}
	out := []any{}
	for _, item := range items {
		out = append(out, orgJSON(item))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetOrgUnit(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	item, err := s.Store.GetOrgUnit(r.Context(), tenantID, r.PathValue("orgUnitId"))
	if err == store.ErrNotFound {
		s.validation(w, "没有找到该组织。")
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orgJSON(item))
}

func orgJSON(item store.OrgUnit) map[string]any {
	var parent any
	if item.ParentID != "" {
		parent = item.ParentID
	}
	return map[string]any{"id": item.ID, "parentId": parent, "name": item.Name}
}

func (s *Server) handleListPersons(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.requireTenant(w, r, false); !ok {
		return
	}
	page, pageSize, ok := s.pageQuery(w, r)
	if !ok {
		return
	}
	// 人员持久化模型尚未核定，当前没有任何人员记录。
	writeJSON(w, http.StatusOK, map[string]any{
		"items":    []any{},
		"page":     page,
		"pageSize": pageSize,
		"total":    0,
	})
}

func (s *Server) handleGetPerson(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.requireTenant(w, r, false); !ok {
		return
	}
	s.validation(w, "没有找到该人员。")
}

func (s *Server) handleListRoles(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	items, err := s.Store.ListRoles(r.Context(), tenantID)
	if err != nil {
		s.internal(w, err)
		return
	}
	out := []any{}
	for _, item := range items {
		out = append(out, map[string]any{"id": item.ID, "name": item.Name})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetRole(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	item, err := s.Store.GetRole(r.Context(), tenantID, r.PathValue("roleId"))
	if err == store.ErrNotFound {
		s.validation(w, "没有找到该角色。")
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": item.ID, "name": item.Name})
}

func (s *Server) handlePutRoleMenus(w http.ResponseWriter, r *http.Request) {
	pri, tenantID, ok := s.requireTenant(w, r, true)
	if !ok {
		return
	}
	var body struct {
		MenuKeys *[]string `json:"menuKeys"`
	}
	if !s.readJSON(w, r, &body) {
		return
	}
	if body.MenuKeys == nil {
		s.validation(w, "请提交菜单键列表。")
		return
	}
	keys := make([]string, 0, len(*body.MenuKeys))
	seen := map[string]struct{}{}
	for _, key := range *body.MenuKeys {
		if _, ok := seen[key]; ok {
			continue
		}
		if !acceptableMenuKey(key) {
			s.validation(w, "菜单键不能是地址或路径。精确预置清单尚未核定。")
			return
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	if err := s.Store.ReplaceRoleMenus(r.Context(), pri.account.ID, tenantID, r.PathValue("roleId"), keys, s.now().Format(time.RFC3339Nano)); err != nil {
		if err == store.ErrNotFound {
			s.validation(w, "没有找到该角色。")
			return
		}
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"menuKeys": keys})
}

func (s *Server) handleGetRoleMenus(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	keys, err := s.Store.RoleMenus(r.Context(), tenantID, r.PathValue("roleId"))
	if err == store.ErrNotFound {
		s.validation(w, "没有找到该角色。")
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"menuKeys": keys})
}

func (s *Server) handlePutDataScope(w http.ResponseWriter, r *http.Request) {
	pri, tenantID, ok := s.requireTenant(w, r, true)
	if !ok {
		return
	}
	var body struct {
		Scope *string `json:"scope"`
	}
	if !s.readJSON(w, r, &body) {
		return
	}
	if body.Scope == nil || !validDataScope(*body.Scope) {
		s.validation(w, "数据范围不在允许的四档之内。")
		return
	}
	if err := s.Store.SetRoleDataScope(r.Context(), pri.account.ID, tenantID, r.PathValue("roleId"), *body.Scope, s.now().Format(time.RFC3339Nano)); err != nil {
		if err == store.ErrNotFound {
			s.validation(w, "没有找到该角色。")
			return
		}
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"scope": *body.Scope})
}

func (s *Server) handleGetDataScope(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	scope, err := s.Store.RoleDataScope(r.Context(), tenantID, r.PathValue("roleId"))
	if err == store.ErrNotFound {
		s.validation(w, "没有找到该角色。")
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	var value any
	if scope != "" {
		value = scope
	}
	writeJSON(w, http.StatusOK, map[string]any{"scope": value})
}

func (s *Server) handleListDicts(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	items, err := s.Store.ListDicts(r.Context(), tenantID)
	if err != nil {
		s.internal(w, err)
		return
	}
	out := []any{}
	for _, item := range items {
		out = append(out, map[string]any{
			"id":     item.ID,
			"name":   item.Name,
			"status": item.Status,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListDictItems(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := s.requireTenant(w, r, false)
	if !ok {
		return
	}
	items, err := s.Store.ListDictItems(r.Context(), tenantID, r.PathValue("dictId"))
	if err != nil {
		s.internal(w, err)
		return
	}
	out := []any{}
	for _, item := range items {
		out = append(out, map[string]any{
			"id":       item.ID,
			"valueKey": item.ValueKey,
			"label":    item.Label,
			"status":   item.Status,
			"sort":     item.Sort,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, false, false)
	if !ok {
		return
	}
	page, pageSize, ok := s.pageQuery(w, r)
	if !ok {
		return
	}
	items, total, err := s.Store.ListAudit(r.Context(), pri.account.ID, pageSize, (page-1)*pageSize)
	if err != nil {
		s.internal(w, err)
		return
	}
	out := []any{}
	for _, item := range items {
		out = append(out, auditJSON(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":    out,
		"page":     page,
		"pageSize": pageSize,
		"total":    total,
	})
}

func (s *Server) handlePortal(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, false, false)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"workEntries": workEntries(pri.account),
		"entries":     []any{},
	})
}

func auditJSON(item store.Audit) map[string]any {
	return map[string]any{
		"id":         item.ID,
		"at":         item.At.UTC().Format(time.RFC3339Nano),
		"actorType":  item.ActorType,
		"actorId":    emptyAsNil(item.ActorID),
		"actorLabel": emptyAsNil(item.ActorLabel),
		"tenantId":   emptyAsNil(item.TenantID),
		"action":     item.Action,
		"objectType": emptyAsNil(item.ObjectType),
		"objectId":   emptyAsNil(item.ObjectID),
		"summary":    item.Summary,
	}
}

func emptyAsNil(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (s *Server) pageQuery(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	page := 1
	pageSize := 20
	q := r.URL.Query()
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			s.validation(w, "分页参数不正确。")
			return 0, 0, false
		}
		page = n
	}
	if raw := q.Get("pageSize"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			s.validation(w, "分页参数不正确。")
			return 0, 0, false
		}
		pageSize = n
	}
	if page < 1 || page > 1_000_000 || pageSize < 1 || pageSize > maxPageSize {
		s.validation(w, "分页参数不正确。")
		return 0, 0, false
	}
	return page, pageSize, true
}

func acceptableMenuKey(key string) bool {
	if key == "" || len(key) > 64 {
		return false
	}
	for _, r := range key {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func validDataScope(scope string) bool {
	switch scope {
	case "self", "org", "org_and_descendants", "all":
		return true
	default:
		return false
	}
}
