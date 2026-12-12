package mahjong

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/pipip677/linzhouji/internal/modules"
)

//go:embed schema.sql
var schemaSQL string

const moduleVersion = "0.1.0"

// Module 麻将记账模块，依赖通过 New 注入（不在包级 init 注册）。
type Module struct {
	svc    *Service
	server *Server
}

// New 构造模块：db 与用户资料提供者由 main 装配。
func New(db *sql.DB, users UserProvider) *Module {
	store := NewStore(db)
	svc := NewService(store, users)
	return &Module{svc: svc, server: NewServer(svc, users)}
}

func (m *Module) Name() string        { return "mahjong" }
func (m *Module) DisplayName() string { return "麻将记账" }
func (m *Module) Version() string     { return moduleVersion }

func (m *Module) Migrate(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, schemaSQL)
	return err
}

// ExtraMigrations 已上线库的增量迁移。SQLite 不支持 ADD COLUMN IF NOT EXISTS，
// 用 pragma 探测列是否存在，保证新库（CREATE 已含列）与旧库（ALTER 加列）都幂等；
// 旧库存量流水回填 confirmed，维持「即转即到账」的历史语义。
func (m *Module) ExtraMigrations() []modules.Migration {
	return []modules.Migration{
		{
			Version: "002_transfer_status",
			Func: func(ctx context.Context, tx *sql.Tx) error {
				rows, err := tx.QueryContext(ctx, `PRAGMA table_info(mj_records)`)
				if err != nil {
					return err
				}
				hasStatus := false
				for rows.Next() {
					var cid int
					var name, ctype string
					var notnull, pk int
					var dflt any
					if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
						rows.Close()
						return err
					}
					if name == "status" {
						hasStatus = true
					}
				}
				rows.Close()
				if !hasStatus {
					if _, err := tx.ExecContext(ctx,
						`ALTER TABLE mj_records ADD COLUMN status TEXT NOT NULL DEFAULT 'confirmed'`); err != nil {
						return err
					}
				}
				_, err = tx.ExecContext(ctx,
					`CREATE INDEX IF NOT EXISTS idx_mj_records_status ON mj_records(room_id, status)`)
				return err
			},
		},
	}
}

func (m *Module) RegisterRoutes(r modules.Router) {
	m.server.RegisterRoutes(r)
}
