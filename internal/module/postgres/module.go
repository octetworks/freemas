package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/octetworks/freemas/sdk"
)

const Name = "postgres"

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New(ctx)
	})
}

type Module struct {
	ctx         context.Context
	connections []*Connection
}

type Connection struct {
	ctx  context.Context
	pool *pgxpool.Pool
}

func New(ctx context.Context) *Module {
	return &Module{
		ctx: ctx,
	}
}

func (m *Module) Name() string {
	return Name
}

func (c *Connection) Ping() error {
	return c.pool.Ping(c.ctx)
}

func (c *Connection) Exec(cmd string) (string, int64, error) {
	tag, err := c.pool.Exec(c.ctx, cmd)
	if err != nil {
		return "", 0, fmt.Errorf("%s: could not execute command: %w", Name, err)
	}

	return tag.String(), tag.RowsAffected(), nil
}

func (c *Connection) Query(query string, args ...any) ([]map[string]any, error) {
	rows, err := c.pool.Query(c.ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: could not execute query: %w", Name, err)
	}

	defer rows.Close()

	result, err := pgx.CollectRows(rows, pgx.RowToMap)
	if err != nil {
		return nil, fmt.Errorf("%s: could not read results: %w", Name, err)
	}

	return result, nil
}

func (m *Module) Connect(url string) (map[string]any, error) {
	pool, err := pgxpool.New(m.ctx, url)
	if err != nil {
		return nil, fmt.Errorf("%s: could not connect to database: %w", Name, err)
	}

	conn := &Connection{
		ctx:  m.ctx,
		pool: pool,
	}

	m.connections = append(m.connections, conn)

	return map[string]any{
		"ping":  conn.Ping,
		"exec":  conn.Exec,
		"query": conn.Query,
	}, nil
}

func (m *Module) Exports() map[string]any {
	return map[string]any{
		"connect": m.Connect,
	}
}

func (m *Module) Close() error {
	for _, conn := range m.connections {
		conn.pool.Close()
	}

	return nil
}
