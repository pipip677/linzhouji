// Package dice 吹牛骰子：纯端上玩法。
// 每台手机各自摇动并保密自己的骰子，叫点与开盅在线下完成，因此没有数据表和
// HTTP 接口；实现 modules.Module 仅为了在模块广场统一暴露入口与展示名。
package dice

import (
	"context"
	"database/sql"

	"github.com/pipip677/linzhouji/internal/modules"
)

const moduleVersion = "0.1.0"

// Module 骰子模块，无服务端依赖。
type Module struct{}

// New 构造模块。
func New() *Module { return &Module{} }

var _ modules.Module = (*Module)(nil)

func (m *Module) Name() string        { return "dice" }
func (m *Module) DisplayName() string { return "吹牛骰子" }
func (m *Module) Version() string     { return moduleVersion }

// Migrate 纯端上模块无需建表。
func (m *Module) Migrate(context.Context, *sql.Tx) error { return nil }

// RegisterRoutes 无服务端接口。
func (m *Module) RegisterRoutes(modules.Router) {}
