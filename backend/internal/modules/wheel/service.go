package wheel

import (
	"context"
	"database/sql"
	"time"
)

type service struct {
	db    *sql.DB
	store store
}

func (s *service) list(ctx context.Context, userID int64) ([]item, error) {
	return s.loadItems(ctx, userID, false)
}

func (s *service) add(ctx context.Context, userID int64, label string) (item, error) {
	label, err := normalizeLabel(label)
	if err != nil {
		return item{}, err
	}

	var added item
	err = s.withList(ctx, userID, false, func(tx *sql.Tx) error {
		items, err := s.store.list(ctx, tx, userID)
		if err != nil {
			return err
		}
		if err := validateAddition(items, label); err != nil {
			return err
		}
		added, err = s.store.insert(ctx, tx, userID, label, sourceCustom, time.Now().Unix())
		return err
	})
	return added, err
}

func (s *service) remove(ctx context.Context, userID, itemID int64) error {
	deleted, err := s.store.remove(ctx, s.db, userID, itemID)
	if err == nil && !deleted {
		return errItemNotFound
	}
	return err
}

func (s *service) reset(ctx context.Context, userID int64) ([]item, error) {
	return s.loadItems(ctx, userID, true)
}

func (s *service) loadItems(ctx context.Context, userID int64, reset bool) ([]item, error) {
	var items []item
	err := s.withList(ctx, userID, reset, func(tx *sql.Tx) error {
		var err error
		items, err = s.store.list(ctx, tx, userID)
		return err
	})
	return items, err
}

// withList 完成首次初始化或恢复默认，并在同一事务中读取或更新清单。
func (s *service) withList(ctx context.Context, userID int64, reset bool, action func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	created, err := s.store.createList(ctx, tx, userID)
	if err != nil {
		return err
	}
	if reset && !created {
		if err := s.store.clear(ctx, tx, userID); err != nil {
			return err
		}
	}
	if created || reset {
		createdAt := time.Now().Unix()
		for _, label := range defaultLabels {
			if _, err := s.store.insert(ctx, tx, userID, label, sourceDefault, createdAt); err != nil {
				return err
			}
		}
	}
	if err := action(tx); err != nil {
		return err
	}
	return tx.Commit()
}
