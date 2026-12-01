package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) SaveSession(ctx context.Context, sess Session, audit Audit) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO auth_session (
				id_hash, subject_type, subject_id, created_at, last_seen_at, expires_at,
				current_tenant_id, csrf_token, revoked_at
			) VALUES (?, ?, ?, ?, ?, ?, NULL, ?, NULL)`,
			sess.IDHash, sess.SubjectType, sess.SubjectID,
			formatTime(sess.CreatedAt), formatTime(sess.LastSeenAt), formatTime(sess.ExpiresAt),
			sess.CSRF,
		)
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, audit)
	})
}

func (s *Store) FindSession(ctx context.Context, idHash string) (Session, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT subject_type, subject_id, created_at, last_seen_at, expires_at,
		       current_tenant_id, csrf_token, revoked_at
		FROM auth_session WHERE id_hash = ?`, idHash)
	var sess Session
	sess.IDHash = idHash
	var created, seen, expires string
	var current, revoked sql.NullString
	err := row.Scan(&sess.SubjectType, &sess.SubjectID, &created, &seen, &expires, &current, &sess.CSRF, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	if sess.CreatedAt, err = parseTime(created); err != nil {
		return Session{}, err
	}
	if sess.LastSeenAt, err = parseTime(seen); err != nil {
		return Session{}, err
	}
	if sess.ExpiresAt, err = parseTime(expires); err != nil {
		return Session{}, err
	}
	if current.Valid {
		sess.CurrentTenantID = current.String
	}
	sess.Revoked = revoked.Valid
	return sess, nil
}

func (s *Store) TouchSession(ctx context.Context, idHash string, seenAt string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE auth_session SET last_seen_at = ? WHERE id_hash = ?`, seenAt, idHash)
	return err
}

func (s *Store) RevokeSession(ctx context.Context, idHash string, revokedAt string, audit Audit) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE auth_session SET revoked_at = ? WHERE id_hash = ? AND revoked_at IS NULL`, revokedAt, idHash)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return insertAudit(ctx, tx, audit)
	})
}
