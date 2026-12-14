package drink

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/platform"
)

//go:embed schema.sql
var schemaSQL string

//go:embed migrations/002_record_kind.sql
var recordKindSQL string

const moduleVersion = "0.1.0"

// Module 喝酒记分模块。依赖通过 New 注入，不在包级 init 注册任何东西
// （WORKFLOW 第 4.2 节：装配只在统一入口 main.go）。
type Module struct {
	svc    *Service
	server *Server
}

// New 构造模块：db 与 platform.Store 由 main 装配后注入。
func New(db *sql.DB, rooms *platform.Store) *Module {
	store := NewStore(db)
	svc := NewService(db, store, rooms)
	return &Module{svc: svc, server: NewServer(svc)}
}

func (m *Module) Name() string        { return "drink" }
func (m *Module) DisplayName() string { return "喝酒记分" }
func (m *Module) Version() string     { return moduleVersion }

func (m *Module) Migrate(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, schemaSQL)
	return err
}

// ExtraMigrations 在已发布的流水表上增量添加类型字段
func (m *Module) ExtraMigrations() []modules.Migration {
	return []modules.Migration{{Version: "002_record_kind", SQL: recordKindSQL}}
}

func (m *Module) RegisterRoutes(r modules.Router) {
	m.server.RegisterRoutes(r)
}
