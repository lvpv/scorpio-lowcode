package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
			"details": []any{},
		},
	})
}

func (s *Server) readJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	media := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
	if media != "application/json" {
		writeErr(w, http.StatusBadRequest, "VALIDATION_FAILED", "请求无法读取。请使用 JSON。")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		writeErr(w, http.StatusBadRequest, "VALIDATION_FAILED", "请求无法读取。请检查提交的内容。")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeErr(w, http.StatusBadRequest, "VALIDATION_FAILED", "请求无法读取。请检查提交的内容。")
		return false
	}
	return true
}

func (s *Server) validation(w http.ResponseWriter, message string) {
	writeErr(w, http.StatusBadRequest, "VALIDATION_FAILED", message)
}

func (s *Server) permission(w http.ResponseWriter) {
	writeErr(w, http.StatusForbidden, "PERMISSION_DENIED", "没有权限完成这个操作。")
}

func (s *Server) mustChange(w http.ResponseWriter) {
	writeErr(w, http.StatusForbidden, "MUST_CHANGE_PASSWORD", "需要先设置新口令，才能进入后续配置。")
}

func (s *Server) unauthenticated(w http.ResponseWriter) {
	writeErr(w, http.StatusUnauthorized, "UNAUTHENTICATED", "尚未登录，刚才的操作没有成功。")
}

func (s *Server) expired(w http.ResponseWriter) {
	writeErr(w, http.StatusUnauthorized, "SESSION_EXPIRED", "会话已过期，刚才的操作没有成功。请重新登录。")
}

func (s *Server) loginFailed(w http.ResponseWriter) {
	writeErr(w, http.StatusUnauthorized, "LOGIN_FAILED", "登录没有成功。请核对后再试，或联系管理者。")
}

func (s *Server) csrfRejected(w http.ResponseWriter) {
	writeErr(w, http.StatusForbidden, "CSRF_REJECTED", "这次提交没有通过会话防护，操作没有成功。")
}

// 缺口占位，不是正式 19 已批准的错误码。
// 已停用租户上的进入和租户内操作：不得做成「仍可进入」，也不得做成「不可进入」。
func (s *Server) tenantEnterUndecided(w http.ResponseWriter) {
	writeErr(w, http.StatusConflict, "TENANT_ENTER_UNDECIDED", "已停用租户上的这次操作尚未核定，既不按成功完成，也不按已批准的停用拒绝处理。")
}

// 缺口占位，不是正式 19 已批准的错误码。个人中心改口令的请求形状尚未核定。
func (s *Server) profilePasswordUndecided(w http.ResponseWriter) {
	writeErr(w, http.StatusConflict, "PASSWORD_CHANGE_UNDECIDED", "当前没有必须先修改的口令。个人中心修改口令的做法尚未核定，本次不修改口令。")
}

func (s *Server) internal(w http.ResponseWriter, err error) {
	s.logf("internal: %v", err)
	writeErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", "这次没有完成，请稍后再试。")
}
