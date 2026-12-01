package store

import "context"

type Dict struct {
	ID     string
	Name   string
	Status string
}

type DictItem struct {
	ID       string
	ValueKey string
	Label    string
	Status   string
	Sort     int
}

func (s *Store) ListDicts(ctx context.Context, tenantID string) ([]Dict, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, status
		FROM dict
		WHERE tenant_id = ?
		ORDER BY name, id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Dict{}
	for rows.Next() {
		var item Dict
		if err := rows.Scan(&item.ID, &item.Name, &item.Status); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) ListDictItems(ctx context.Context, tenantID, dictID string) ([]DictItem, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM dict WHERE id = ? AND tenant_id = ?`, dictID, tenantID).Scan(&n); err != nil {
		return nil, err
	}
	if n == 0 {
		return []DictItem{}, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, value_key, label, status, sort
		FROM dict_item
		WHERE dict_id = ?
		ORDER BY sort, id`, dictID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DictItem{}
	for rows.Next() {
		var item DictItem
		if err := rows.Scan(&item.ID, &item.ValueKey, &item.Label, &item.Status, &item.Sort); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
