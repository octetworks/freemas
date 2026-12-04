package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/octetworks/particle"
)

const Name = "postgres"

type Module struct {
	ctx         context.Context
	connections []*Connection
}

func New(ctx context.Context) *Module {
	return &Module{ctx: ctx}
}

func (m *Module) connectFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{nil, fmt.Errorf("%s: Connect expects a string", Name)}, nil
		}

		url, ok := args[0].(string)
		if !ok {
			return []any{nil, fmt.Errorf("%s: Connect expects a string, got %T", Name, args[0])}, nil
		}

		pool, err := pgxpool.New(m.ctx, url)
		if err != nil {
			return []any{nil, fmt.Errorf("%s: could not connect to database: %w", Name, err)}, nil
		}

		connection := &Connection{
			ctx:  m.ctx,
			pool: pool,
		}

		m.connections = append(m.connections, connection)

		return []any{connection, nil}, nil
	}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) Lookup(name string) (any, bool) {
	if name != "Connect" {
		return nil, false
	}

	return m.connectFunc(), true
}

func (m *Module) Close() error {
	for _, connection := range m.connections {
		connection.pool.Close()
	}

	return nil
}
