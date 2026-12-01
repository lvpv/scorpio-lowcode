package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/lvpv/scorpio-lowcode/server/internal/secret"
)

func (s *Store) AddAudit(ctx context.Context, audit Audit) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		return insertAudit(ctx, tx, audit)
	})
}

func (s *Store) ListAudit(ctx context.Context, callerID string, limit, offset int) ([]Audit, int, error) {
	const where = `
		WHERE a.tenant_id IS NULL
		   OR a.tenant_id IN (
		        SELECT tenant_id FROM tenant_admin_grant WHERE platform_account_id = ?
		   )`
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log a `+where, callerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.at, a.actor_type, a.actor_id, a.actor_label, a.tenant_id,
		       a.action, a.object_type, a.object_id, a.summary
		FROM audit_log a `+where+`
		ORDER BY a.at DESC, a.id DESC
		LIMIT ? OFFSET ?`, callerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Audit{}
	for rows.Next() {
		item, err := scanAudit(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func insertAudit(ctx context.Context, tx *sql.Tx, audit Audit) error {
	if audit.ID == "" {
		id, err := secret.RandomID()
		if err != nil {
			return err
		}
		audit.ID = id
	}
	at := audit.AtMust
	if at == "" {
		at = formatTime(audit.At)
	}
	if at == "" {
		at = formatTime(time.Now().UTC())
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO audit_log (
			id, at, actor_type, actor_id, actor_label, tenant_id, action, object_type, object_id, summary
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		audit.ID, at, audit.ActorType,
		nullString(audit.ActorID), nullString(audit.ActorLabel), nullString(audit.TenantID),
		audit.Action, nullString(audit.ObjectType), nullString(audit.ObjectID), audit.Summary,
	)
	return err
}

func scanAudit(row interface{ Scan(...any) error }) (Audit, error) {
	var item Audit
	var at string
	var actorID, actorLabel, tenantID, objectType, objectID sql.NullString
	if err := row.Scan(
		&item.ID, &at, &item.ActorType, &actorID, &actorLabel, &tenantID,
		&item.Action, &objectType, &objectID, &item.Summary,
	); err != nil {
		return Audit{}, err
	}
	parsed, err := parseTime(at)
	if err != nil {
		return Audit{}, err
	}
	item.At = parsed
	item.ActorID = actorID.String
	item.ActorLabel = actorLabel.String
	item.TenantID = tenantID.String
	item.ObjectType = objectType.String
	item.ObjectID = objectID.String
	return item, nil
}
