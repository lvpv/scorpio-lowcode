package httpapi

import (
	"net/http"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
	"github.com/lvpv/scorpio-lowcode/server/internal/store"
)

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !s.readJSON(w, r, &body) {
		return
	}
	if body.Username == "" || body.Password == "" {
		s.validation(w, "请填写账号和口令。")
		return
	}
	if len(body.Password) > 72 {
		s.validation(w, "口令超出当前存储组件能够接受的长度，这次没有保存。")
		return
	}
	accounts, err := s.Store.PlatformAccountsByUsername(r.Context(), body.Username)
	if err != nil {
		s.internal(w, err)
		return
	}
	// 人员身份的 R1/R2 尚未核定，本刀没有人员表。候选只包含该用户名下的平台账号，含已停用。
	// 先按口令计数，再判断唯一命中是否可登录。已停用账号口令正确时不得先把它从候选里拿掉。
	matched := []store.PlatformAccount{}
	for _, acc := range accounts {
		if secret.VerifyPassword(acc.PasswordHash, body.Password) {
			matched = append(matched, acc)
		}
	}
	if len(accounts) == 0 {
		secret.VerifyPassword(s.DummyHash, body.Password)
	}
	now := s.now()
	if len(matched) != 1 || matched[0].Status != "active" {
		if err := s.Store.AddAudit(r.Context(), store.Audit{
			At:         now,
			ActorType:  "unknown",
			ActorLabel: body.Username,
			Action:     "login_failed",
			Summary:    "登录没有成功",
		}); err != nil {
			s.internal(w, err)
			return
		}
		s.loginFailed(w)
		return
	}
	acc := matched[0]
	raw, err := secret.RandomToken()
	if err != nil {
		s.internal(w, err)
		return
	}
	csrf, err := secret.RandomToken()
	if err != nil {
		s.internal(w, err)
		return
	}
	if err := s.Store.SaveSession(r.Context(), store.Session{
		IDHash:      secret.HashToken(raw),
		SubjectType: "platform_account",
		SubjectID:   acc.ID,
		CreatedAt:   now,
		LastSeenAt:  now,
		ExpiresAt:   now.Add(s.SessionTTL),
		CSRF:        csrf,
	}, store.Audit{
		At:         now,
		ActorType:  "platform_account",
		ActorID:    acc.ID,
		ActorLabel: acc.Username,
		Action:     "login_succeeded",
		ObjectType: "platform_account",
		ObjectID:   acc.ID,
		Summary:    "登录成功",
	}); err != nil {
		s.internal(w, err)
		return
	}
	s.setSessionCookies(w, raw, csrf)
	writeJSON(w, http.StatusOK, map[string]any{
		"subjectType":        "platform_account",
		"subjectId":          acc.ID,
		"mustChangePassword": acc.MustChangePassword,
		"tenantId":           nil,
		"currentTenantId":    nil,
	})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, true, true)
	if !ok {
		return
	}
	if !pri.account.MustChangePassword {
		s.profilePasswordUndecided(w)
		return
	}
	var body struct {
		NewPassword string `json:"newPassword"`
	}
	if !s.readJSON(w, r, &body) {
		return
	}
	if body.NewPassword == "" {
		s.validation(w, "请填写新口令。")
		return
	}
	if len(body.NewPassword) > 72 {
		s.validation(w, "口令超出当前存储组件能够接受的长度，这次没有保存。")
		return
	}
	hash, err := secret.HashPassword(body.NewPassword, s.BcryptCost)
	if err != nil {
		s.internal(w, err)
		return
	}
	if err := s.Store.CompleteForcedPasswordChange(r.Context(), pri.account.ID, hash); err != nil {
		if err == store.ErrNotAllowed {
			s.profilePasswordUndecided(w)
			return
		}
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mustChangePassword": false})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, true, true)
	if !ok {
		return
	}
	now := s.now()
	if err := s.Store.RevokeSession(r.Context(), pri.session.IDHash, now.Format(time.RFC3339Nano), store.Audit{
		At:         now,
		ActorType:  "platform_account",
		ActorID:    pri.account.ID,
		ActorLabel: pri.account.Username,
		Action:     "logout",
		ObjectType: "platform_account",
		ObjectID:   pri.account.ID,
		Summary:    "退出",
	}); err != nil {
		s.internal(w, err)
		return
	}
	s.clearSessionCookies(w)
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	pri, ok := s.requirePlatform(w, r, false, true)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.sessionBody(r, pri))
}

func (s *Server) sessionBody(r *http.Request, pri principal) map[string]any {
	var current any
	var tenantStatus any
	if pri.session.CurrentTenantID != "" {
		current = pri.session.CurrentTenantID
		status, err := s.Store.TenantAccess(r.Context(), pri.account.ID, pri.session.CurrentTenantID)
		if err == nil {
			tenantStatus = status
		}
	}
	return map[string]any{
		"subjectType":        "platform_account",
		"subjectId":          pri.account.ID,
		"displayName":        pri.account.Username,
		"mustChangePassword": pri.account.MustChangePassword,
		"tenantId":           nil,
		"currentTenantId":    current,
		"tenantStatus":       tenantStatus,
		"workEntries":        workEntries(pri.account),
	}
}
