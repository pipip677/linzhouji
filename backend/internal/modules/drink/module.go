package drink

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"net/http"

	"github.com/pipip677/shenmu-jiuju/internal/modules"
)

//go:embed schema.sql
var schemaSQL string

const moduleVersion = "0.1.0"

// Module 喝酒记分模块。业务 handler/service/store 在后续小步补齐，
// 当前先打通「模块注册 → 迁移 → 路由」装配链路。
type Module struct{}

func New() *Module { return &Module{} }

func (m *Module) Name() string        { return "drink" }
func (m *Module) DisplayName() string { return "喝酒记分" }
func (m *Module) Version() string     { return moduleVersion }

func (m *Module) Migrate(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, schemaSQL)
	return err
}

func (m *Module) RegisterRoutes(r modules.Router) {
	r.Handle("GET /v1/rooms/{code}/drink/ping", http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			// 占位：证明模块路由已挂载，业务接口见 docs/API.md 第 3 节。
			writeJSON(w, http.StatusOK, map[string]any{
				"module":  m.Name(),
				"version": moduleVersion,
				"room":    req.PathValue("code"),
				"ok":      true,
			})
		},
	))
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
