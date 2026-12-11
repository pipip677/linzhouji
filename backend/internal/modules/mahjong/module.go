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

func (m *Module) RegisterRoutes(r modules.Router) {
	m.server.RegisterRoutes(r)
}
