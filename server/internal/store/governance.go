package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) ListOrgUnits(ctx context.Context, tenantID string) ([]OrgUnit, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, parent_id, name
		FROM org_unit
		WHERE tenant_id = ?
		ORDER BY COALESCE(parent_id, ''), name, id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrgUnit{}
	for rows.Next() {
		var item OrgUnit
		var parent sql.NullString
		if err := rows.Scan(&item.ID, &parent, &item.Name); err != nil {
			return nil, err
		}
		item.TenantID = tenantID
		item.ParentID = parent.String
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetOrgUnit(ctx context.Context, tenantID, orgID string) (OrgUnit, error) {
	var item OrgUnit
	var parent sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, parent_id, name FROM org_unit WHERE tenant_id = ? AND id = ?`,
		tenantID, orgID).Scan(&item.ID, &parent, &item.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return OrgUnit{}, ErrNotFound
	}
	if err != nil {
		return OrgUnit{}, err
	}
	item.TenantID = tenantID
	item.ParentID = parent.String
	return item, nil
}

func (s *Store) ListRoles(ctx context.Context, tenantID string) ([]Role, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name FROM role WHERE tenant_id = ? ORDER BY name, id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Role{}
	for rows.Next() {
		var item Role
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		item.TenantID = tenantID
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetRole(ctx context.Context, tenantID, roleID string) (Role, error) {
	var item Role
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name FROM role WHERE tenant_id = ? AND id = ?`, tenantID, roleID).Scan(&item.ID, &item.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, ErrNotFound
	}
	if err != nil {
		return Role{}, err
	}
	item.TenantID = tenantID
	return item, nil
}

func (s *Store) ReplaceRoleMenus(ctx context.Context, callerID, tenantID, roleID string, keys []string, now string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if err := ensureRole(ctx, tx, tenantID, roleID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM role_menu WHERE role_id = ?`, roleID); err != nil {
			return err
		}
		for i, key := range keys {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO role_menu (role_id, menu_key, position) VALUES (?, ?, ?)`,
				roleID, key, i); err != nil {
				return err
			}
		}
		return insertAudit(ctx, tx, Audit{
			AtMust:     now,
			ActorType:  "platform_account",
			ActorID:    callerID,
			TenantID:   tenantID,
			Action:     "role_menus_replaced",
			ObjectType: "role",
			ObjectID:   roleID,
			Summary:    "更新了角色的菜单授权",
		})
	})
}

func (s *Store) RoleMenus(ctx context.Context, tenantID, roleID string) ([]string, error) {
	if _, err := s.GetRole(ctx, tenantID, roleID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT menu_key FROM role_menu WHERE role_id = ? ORDER BY position, menu_key`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

func (s *Store) SetRoleDataScope(ctx context.Context, callerID, tenantID, roleID, scope, now string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if err := ensureRole(ctx, tx, tenantID, roleID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO role_data_scope (role_id, scope) VALUES (?, ?)
			ON CONFLICT (role_id) DO UPDATE SET scope = excluded.scope`, roleID, scope); err != nil {
			return err
		}
		return insertAudit(ctx, tx, Audit{
			AtMust:     now,
			ActorType:  "platform_account",
			ActorID:    callerID,
			TenantID:   tenantID,
			Action:     "role_data_scope_set",
			ObjectType: "role",
			ObjectID:   roleID,
			Summary:    "更新了角色的数据范围",
		})
	})
}

func (s *Store) RoleDataScope(ctx context.Context, tenantID, roleID string) (string, error) {
	if _, err := s.GetRole(ctx, tenantID, roleID); err != nil {
		return "", err
	}
	var scope string
	err := s.db.QueryRowContext(ctx, `SELECT scope FROM role_data_scope WHERE role_id = ?`, roleID).Scan(&scope)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return scope, err
}

func ensureRole(ctx context.Context, tx *sql.Tx, tenantID, roleID string) error {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM role WHERE tenant_id = ? AND id = ?`, tenantID, roleID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
