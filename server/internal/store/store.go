package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) withTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) Bootstrap(ctx context.Context, username, password string, now time.Time, cost int) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM platform_account`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		username = strings.TrimSpace(username)
		if username == "" || password == "" {
			return ErrBootstrapCredentialsMissing
		}
		hash, err := secret.HashPassword(password, cost)
		if err != nil {
			return err
		}
		id, err := secret.RandomID()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO platform_account (id, username, password_hash, must_change_password, status, created_at)
			VALUES (?, ?, ?, 1, 'active', ?)`,
			id, username, hash, formatTime(now),
		)
		return err
	})
}

func (s *Store) PlatformAccountsByUsername(ctx context.Context, username string) ([]PlatformAccount, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, username, password_hash, must_change_password, status, created_at
		FROM platform_account WHERE username = ?`, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PlatformAccount{}
	for rows.Next() {
		acc, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, acc)
	}
	return out, rows.Err()
}

func (s *Store) PlatformAccountByID(ctx context.Context, id string) (PlatformAccount, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, username, password_hash, must_change_password, status, created_at
		FROM platform_account WHERE id = ?`, id)
	acc, err := scanAccount(row)
	if errors.Is(err, sql.ErrNoRows) {
		return PlatformAccount{}, ErrNotFound
	}
	return acc, err
}

func (s *Store) CompleteForcedPasswordChange(ctx context.Context, accountID, hash string) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE platform_account
		SET password_hash = ?, must_change_password = 0
		WHERE id = ? AND must_change_password = 1`, hash, accountID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotAllowed
	}
	return nil
}

func scanAccount(row interface{ Scan(...any) error }) (PlatformAccount, error) {
	var acc PlatformAccount
	var must int
	var created string
	err := row.Scan(&acc.ID, &acc.Username, &acc.PasswordHash, &must, &acc.Status, &created)
	if err != nil {
		return PlatformAccount{}, err
	}
	acc.MustChangePassword = must == 1
	acc.CreatedAt, err = parseTime(created)
	if err != nil {
		return PlatformAccount{}, err
	}
	return acc, nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, value)
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
