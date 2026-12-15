package wheel

import (
	"context"
	"database/sql"
)

type store struct{}

func (store) createList(ctx context.Context, tx *sql.Tx, userID int64) (bool, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO wheel_lists (user_id) VALUES (?) ON CONFLICT(user_id) DO NOTHING`, userID)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

func (store) list(ctx context.Context, tx *sql.Tx, userID int64) ([]item, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, label, source, created_at FROM wheel_items WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]item, 0)
	for rows.Next() {
		var item item
		if err := rows.Scan(&item.ID, &item.Label, &item.Source, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (store) insert(ctx context.Context, tx *sql.Tx, userID int64, label, source string, createdAt int64) (item, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO wheel_items (user_id, label, source, created_at) VALUES (?, ?, ?, ?)`,
		userID, label, source, createdAt)
	if err != nil {
		return item{}, err
	}
	id, err := result.LastInsertId()
	return item{ID: id, Label: label, Source: source, CreatedAt: createdAt}, err
}

func (store) remove(ctx context.Context, db *sql.DB, userID, itemID int64) (bool, error) {
	result, err := db.ExecContext(ctx, `DELETE FROM wheel_items WHERE user_id = ? AND id = ?`, userID, itemID)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

func (store) clear(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM wheel_items WHERE user_id = ?`, userID)
	return err
}
