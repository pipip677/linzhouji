// Package modules 定义业务模块的统一扩展点。
// 新模块 = 新建 internal/modules/<name>/ 实现 Module 接口 + main 清单加一行，
// platform 层与其他模块零改动（见 docs/ARCHITECTURE.md 第 2 节）。
package modules

import (
	"context"
	"database/sql"
	"net/http"
)

// Router 是模块注册路由所需的最小能力，由 main 用标准库 ServeMux 适配，
// 避免模块直接依赖具体路由框架。
type Router interface {
	Handle(pattern string, handler http.Handler)
}

// Module 业务模块统一接口。
type Module interface {
	// Name 模块唯一 id，如 "drink"，同时用于 URL 前缀与模块广场下发。
	Name() string
	// DisplayName 模块广场展示名。
	DisplayName() string
	// Version 语义化版本，服务端按此控制灰度/兼容。
	Version() string
	// Migrate 在事务内完成本模块建表/迁移，失败则整体回滚。
	Migrate(ctx context.Context, tx *sql.Tx) error
	// RegisterRoutes 挂载 /v1/rooms/{code}/<name>/... 下的路由。
	RegisterRoutes(r Router)
}

// Migration 模块的一条增量迁移，Version 在模块内唯一且单调。
// 简单变更填 SQL；需要条件判断（如 SQLite 加列前探测列是否存在）时填 Func，
// 二者取其一，Func 优先。
type Migration struct {
	Version string
	SQL     string
	Func    func(ctx context.Context, tx *sql.Tx) error
}

// VersionedMigrator 是可选接口：模块在 init 建表之后还需要增量演进
// （如给已上线的表加列）时实现。storage 按 Version 顺序执行，
// 已应用的版本记录到 schema_migrations，重复启动幂等。
type VersionedMigrator interface {
	ExtraMigrations() []Migration
}

// Info 模块广场下发项，对应 proto ModuleInfo。
type Info struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Enabled   bool   `json:"enabled"`
	EntryPath string `json:"entryPath"`
	Sort      int    `json:"sort"`
}

// Descriptor 模块自描述，供模块广场接口统一收集。
func Descriptor(m Module, enabled bool, entryPath string, sort int) Info {
	return Info{
		ID:        m.Name(),
		Name:      m.DisplayName(),
		Version:   m.Version(),
		Enabled:   enabled,
		EntryPath: entryPath,
		Sort:      sort,
	}
}
