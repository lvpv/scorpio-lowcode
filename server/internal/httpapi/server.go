package httpapi

import (
	"log"
	"net/http"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

const (
	sessionCookie = "scorpio_session"
	csrfCookie    = "scorpio_csrf"
	maxPageSize   = 100
)

type Server struct {
	Store      *store.Store
	SessionTTL time.Duration
	BcryptCost int
	Clock      func() time.Time
	DummyHash  string
	Logger     *log.Logger
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/change-password", s.handleChangePassword)
	mux.HandleFunc("POST /api/v1/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/v1/auth/session", s.handleSession)
	mux.HandleFunc("POST /api/v1/platform/tenants", s.handleCreateTenant)
	mux.HandleFunc("GET /api/v1/platform/tenants", s.handleListTenants)
	mux.HandleFunc("POST /api/v1/platform/tenants/{tenantId}/disable", s.handleDisableTenant)
	mux.HandleFunc("POST /api/v1/platform/tenants/{tenantId}/enter", s.handleEnterTenant)
	mux.HandleFunc("POST /api/v1/platform/tenants/{tenantId}/grants", s.handleGrantTenant)
	mux.HandleFunc("GET /api/v1/org-units", s.handleListOrgUnits)
	mux.HandleFunc("GET /api/v1/org-units/{orgUnitId}", s.handleGetOrgUnit)
	mux.HandleFunc("GET /api/v1/persons", s.handleListPersons)
	mux.HandleFunc("GET /api/v1/persons/{personId}", s.handleGetPerson)
	mux.HandleFunc("GET /api/v1/roles", s.handleListRoles)
	mux.HandleFunc("GET /api/v1/roles/{roleId}", s.handleGetRole)
	mux.HandleFunc("PUT /api/v1/roles/{roleId}/menus", s.handlePutRoleMenus)
	mux.HandleFunc("GET /api/v1/roles/{roleId}/menus", s.handleGetRoleMenus)
	mux.HandleFunc("PUT /api/v1/roles/{roleId}/data-scope", s.handlePutDataScope)
	mux.HandleFunc("GET /api/v1/roles/{roleId}/data-scope", s.handleGetDataScope)
	mux.HandleFunc("GET /api/v1/audit-logs", s.handleAuditLogs)
	mux.HandleFunc("GET /api/v1/dicts", s.handleListDicts)
	mux.HandleFunc("GET /api/v1/dicts/{dictId}/items", s.handleListDictItems)
	mux.HandleFunc("GET /api/v1/portal", s.handlePortal)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "NOT_FOUND", "没有这个接口。")
	})
	return mux
}

func (s *Server) now() time.Time {
	if s.Clock != nil {
		return s.Clock().UTC()
	}
	return time.Now().UTC()
}

func (s *Server) logf(format string, args ...any) {
	if s.Logger != nil {
		s.Logger.Printf(format, args...)
		return
	}
	log.Printf(format, args...)
}

type principal struct {
	account store.PlatformAccount
	session store.Session
}

func (s *Server) requirePlatform(w http.ResponseWriter, r *http.Request, mutating, allowForced bool) (principal, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		s.unauthenticated(w)
		return principal{}, false
	}
	sess, err := s.Store.FindSession(r.Context(), secret.HashToken(cookie.Value))
	if err != nil {
		if err == store.ErrNotFound {
			s.unauthenticated(w)
			return principal{}, false
		}
		s.internal(w, err)
		return principal{}, false
	}
	if sess.Revoked || sess.SubjectType != "platform_account" {
		s.unauthenticated(w)
		return principal{}, false
	}
	if !s.now().Before(sess.ExpiresAt) {
		s.expired(w)
		return principal{}, false
	}
	if mutating && !secret.TokensEqual(r.Header.Get("X-CSRF-Token"), sess.CSRF) {
		s.csrfRejected(w)
		return principal{}, false
	}
	acc, err := s.Store.PlatformAccountByID(r.Context(), sess.SubjectID)
	if err != nil {
		if err == store.ErrNotFound {
			s.unauthenticated(w)
			return principal{}, false
		}
		s.internal(w, err)
		return principal{}, false
	}
	if acc.Status != "active" {
		s.unauthenticated(w)
		return principal{}, false
	}
	if acc.MustChangePassword && !allowForced {
		s.mustChange(w)
		return principal{}, false
	}
	if err := s.Store.TouchSession(r.Context(), sess.IDHash, s.now().Format(time.RFC3339Nano)); err != nil {
		s.logf("touch session: %v", err)
	}
	return principal{account: acc, session: sess}, true
}

func (s *Server) requireTenant(w http.ResponseWriter, r *http.Request, mutating bool) (principal, string, bool) {
	pri, ok := s.requirePlatform(w, r, mutating, false)
	if !ok {
		return principal{}, "", false
	}
	if pri.session.CurrentTenantID == "" {
		writeErr(w, http.StatusForbidden, "PERMISSION_DENIED", "需要先进入租户，才能进行租户内管理。")
		return principal{}, "", false
	}
	status, err := s.Store.TenantAccess(r.Context(), pri.account.ID, pri.session.CurrentTenantID)
	if err == store.ErrNotAllowed {
		s.permission(w)
		return principal{}, "", false
	}
	if err != nil {
		s.internal(w, err)
		return principal{}, "", false
	}
	if status != "active" {
		s.tenantEnterUndecided(w)
		return principal{}, "", false
	}
	return pri, pri.session.CurrentTenantID, true
}

func (s *Server) setSessionCookies(w http.ResponseWriter, raw, csrf string) {
	maxAge := int(s.SessionTTL.Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: raw, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	})
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: csrf, Path: "/", HttpOnly: false,
		SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	})
}

func (s *Server) clearSessionCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: "", Path: "/", HttpOnly: false,
		SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

func tenantJSON(item store.Tenant) map[string]any {
	return map[string]any{
		"id":        item.ID,
		"name":      item.Name,
		"status":    item.Status,
		"createdAt": item.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func workEntries(acc store.PlatformAccount) map[string]bool {
	return map[string]bool{
		"manager": acc.Status == "active" && !acc.MustChangePassword,
		"builder": false,
		"user":    false,
	}
}
