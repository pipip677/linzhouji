package wheel

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/pipip677/linzhouji/internal/modules"
)

//go:embed schema.sql
var schemaSQL string

type module struct {
	server *server
}

func New(db *sql.DB) modules.Module {
	return &module{server: &server{service: &service{db: db}}}
}

func (*module) Name() string        { return "wheel" }
func (*module) DisplayName() string { return "今天吃点甚" }
func (*module) Version() string     { return "0.1.0" }

func (*module) Migrate(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, schemaSQL)
	return err
}

func (m *module) RegisterRoutes(r modules.Router) {
	m.server.registerRoutes(r)
}
