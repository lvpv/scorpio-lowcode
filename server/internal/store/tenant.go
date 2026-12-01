package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
)

func (s *Store) CreateTenant(ctx context.Context, callerID, name string, now string) (Tenant, error) {
	var out Tenant
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		id, err := secret.RandomID()
		if err != nil {
			return err
		}
		grantID, err := secret.RandomID()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tenant (id, name, status, created_at, created_by_platform_account_id)
			VALUES (?, ?, 'active', ?, ?)`, id, name, now, callerID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tenant_admin_grant (
				id, tenant_id, platform_account_id, granted_by_platform_account_id, granted_at
			) VALUES (?, ?, ?, ?, ?)`, grantID, id, callerID, callerID, now); err != nil {
			return err
		}
		if err := insertAudit(ctx, tx, Audit{
			AtMust:     now,
			ActorType:  "platform_account",
			ActorID:    callerID,
			TenantID:   id,
			Action:     "tenant_created",
			ObjectType: "tenant",
			ObjectID:   id,
			Summary:    "创建租户",
		}); err != nil {
			return err
		}
		created, err := parseTime(now)
		if err != nil {
			return err
		}
		out = Tenant{ID: id, Name: name, Status: "active", CreatedAt: created}
		return nil
	})
	return out, err
}

func (s *Store) ListTenants(ctx context.Context, callerID string) ([]Tenant, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.status, t.created_at
		FROM tenant t
		JOIN tenant_admin_grant g ON g.tenant_id = t.id
		WHERE g.platform_account_id = ?
		ORDER BY t.created_at ASC, t.id ASC`, callerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tenant{}
	for rows.Next() {
		item, err := scanTenant(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) DisableTenant(ctx context.Context, callerID, tenantID, now string) (Tenant, error) {
	var out Tenant
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		if err := requireGrant(ctx, tx, callerID, tenantID); err != nil {
			return err
		}
		item, err := loadTenant(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if item.Status != "disabled" {
			if _, err := tx.ExecContext(ctx, `UPDATE tenant SET status = 'disabled' WHERE id = ?`, tenantID); err != nil {
				return err
			}
			item.Status = "disabled"
			if err := insertAudit(ctx, tx, Audit{
				AtMust:     now,
				ActorType:  "platform_account",
				ActorID:    callerID,
				TenantID:   tenantID,
				Action:     "tenant_disabled",
				ObjectType: "tenant",
				ObjectID:   tenantID,
				Summary:    "停用租户",
			}); err != nil {
				return err
			}
		}
		out = item
		return nil
	})
	return out, err
}

func (s *Store) EnterTenant(ctx context.Context, callerID, sessionHash, tenantID, now string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if err := requireGrant(ctx, tx, callerID, tenantID); err != nil {
			return err
		}
		item, err := loadTenant(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if item.Status != "active" {
			return ErrDisabledTenantUndecided
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE auth_session SET current_tenant_id = ? WHERE id_hash = ? AND revoked_at IS NULL`,
			tenantID, sessionHash)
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
		return insertAudit(ctx, tx, Audit{
			AtMust:     now,
			ActorType:  "platform_account",
			ActorID:    callerID,
			TenantID:   tenantID,
			Action:     "tenant_entered",
			ObjectType: "tenant",
			ObjectID:   tenantID,
			Summary:    "进入租户",
		})
	})
}

func (s *Store) GrantTenantAdmin(ctx context.Context, callerID, tenantID, targetID, now string) (Grant, error) {
	var out Grant
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		if err := requireGrant(ctx, tx, callerID, tenantID); err != nil {
			return err
		}
		var status string
		err := tx.QueryRowContext(ctx, `SELECT status FROM platform_account WHERE id = ?`, targetID).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && status != "active") {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var existing string
		err = tx.QueryRowContext(ctx, `
			SELECT id FROM tenant_admin_grant WHERE tenant_id = ? AND platform_account_id = ?`,
			tenantID, targetID).Scan(&existing)
		if err == nil {
			out = Grant{ID: existing, TenantID: tenantID, PlatformAccountID: targetID}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		id, err := secret.RandomID()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tenant_admin_grant (
				id, tenant_id, platform_account_id, granted_by_platform_account_id, granted_at
			) VALUES (?, ?, ?, ?, ?)`, id, tenantID, targetID, callerID, now); err != nil {
			return err
		}
		if err := insertAudit(ctx, tx, Audit{
			AtMust:     now,
			ActorType:  "platform_account",
			ActorID:    callerID,
			TenantID:   tenantID,
			Action:     "tenant_grant_created",
			ObjectType: "tenant_admin_grant",
			ObjectID:   id,
			Summary:    "授予租户管理授权",
		}); err != nil {
			return err
		}
		out = Grant{ID: id, TenantID: tenantID, PlatformAccountID: targetID}
		return nil
	})
	return out, err
}

func (s *Store) TenantAccess(ctx context.Context, callerID, tenantID string) (string, error) {
	var status string
	err := s.db.QueryRowContext(ctx, `
		SELECT t.status
		FROM tenant t
		JOIN tenant_admin_grant g ON g.tenant_id = t.id
		WHERE t.id = ? AND g.platform_account_id = ?`, tenantID, callerID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotAllowed
	}
	return status, err
}

func requireGrant(ctx context.Context, tx *sql.Tx, callerID, tenantID string) error {
	var one int
	err := tx.QueryRowContext(ctx, `
		SELECT 1 FROM tenant_admin_grant WHERE platform_account_id = ? AND tenant_id = ?`,
		callerID, tenantID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotAllowed
	}
	return err
}

func loadTenant(ctx context.Context, tx *sql.Tx, tenantID string) (Tenant, error) {
	row := tx.QueryRowContext(ctx, `SELECT id, name, status, created_at FROM tenant WHERE id = ?`, tenantID)
	item, err := scanTenant(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Tenant{}, ErrNotAllowed
	}
	return item, err
}

func scanTenant(row interface{ Scan(...any) error }) (Tenant, error) {
	var item Tenant
	var created string
	if err := row.Scan(&item.ID, &item.Name, &item.Status, &created); err != nil {
		return Tenant{}, err
	}
	parsed, err := parseTime(created)
	if err != nil {
		return Tenant{}, err
	}
	item.CreatedAt = parsed
	return item, nil
}
