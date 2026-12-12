// Package storage 管理 SQLite 连接与迁移编排。
// 选用 modernc.org/sqlite 纯 Go 驱动：静态编译进单二进制，docker 构建免 CGO。
package storage

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"time"

	_ "modernc.org/sqlite"

	"github.com/pipip677/linzhouji/internal/modules"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Open 打开（必要时创建）SQLite 数据库并设置生产所需 pragma。
func Open(ctx context.Context, path string) (*sql.DB, error) {
	dsn := path + "?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 sqlite: %w", err)
	}
	// SQLite 单文件多连接写竞争无意义，连接池收敛到 1 个写连接。
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite ping: %w", err)
	}
	return db, nil
}

// Migrate 先执行内置平台迁移，再按模块清单执行各模块自带迁移。
// 全部在独立事务中完成，任一失败整体回滚。
func Migrate(ctx context.Context, db *sql.DB, mods []modules.Module) error {
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at INTEGER NOT NULL
		)`); err != nil {
		return err
	}

	applied, err := loadApplied(ctx, db)
	if err != nil {
		return err
	}

	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Unix()
	for _, name := range names {
		version := "platform/" + name
		if applied[version] {
			continue
		}
		sqlText, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
			return fmt.Errorf("迁移 %s: %w", name, err)
		}
		if err := markApplied(ctx, tx, version, now); err != nil {
			return err
		}
	}

	for _, mod := range mods {
		// init：模块首次建表，已应用则跳过。
		initVersion := "module/" + mod.Name() + "/init"
		if !applied[initVersion] {
			if err := mod.Migrate(ctx, tx); err != nil {
				return fmt.Errorf("模块 %s 迁移: %w", mod.Name(), err)
			}
			if err := markApplied(ctx, tx, initVersion, now); err != nil {
				return err
			}
		}

		// 增量迁移：实现 VersionedMigrator 的模块按版本顺序执行，幂等。
		if vm, ok := mod.(modules.VersionedMigrator); ok {
			for _, m := range vm.ExtraMigrations() {
				mv := "module/" + mod.Name() + "/" + m.Version
				if applied[mv] {
					continue
				}
				if m.Func != nil {
					if err := m.Func(ctx, tx); err != nil {
						return fmt.Errorf("模块 %s 增量迁移 %s: %w", mod.Name(), m.Version, err)
					}
				} else if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
					return fmt.Errorf("模块 %s 增量迁移 %s: %w", mod.Name(), m.Version, err)
				}
				if err := markApplied(ctx, tx, mv, now); err != nil {
					return err
				}
			}
		}
	}
	return tx.Commit()
}

func loadApplied(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out[v] = true
	}
	return out, rows.Err()
}

func markApplied(ctx context.Context, tx *sql.Tx, version string, ts int64) error {
	_, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)",
		version, ts)
	return err
}
