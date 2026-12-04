package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/octetworks/particle"
)

type Connection struct {
	ctx  context.Context
	pool *pgxpool.Pool
}

func (c *Connection) pingFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		return []any{c.pool.Ping(c.ctx)}, nil
	}
}

func (c *Connection) exec(args []any) (string, int64, error) {
	if len(args) < 1 {
		return "", 0, fmt.Errorf("%s: Exec expects a string command", Name)
	}

	command, ok := args[0].(string)
	if !ok {
		return "", 0, fmt.Errorf("%s: Exec expects a string command, got %T", Name, args[0])
	}

	var queryArgs []any
	if len(args) > 1 {
		queryArgs, ok = args[1].([]any)
		if !ok {
			return "", 0, fmt.Errorf("%s: Exec expects an array of arguments, got %T", Name, args[1])
		}
	}

	tag, err := c.pool.Exec(c.ctx, command, queryArgs...)
	if err != nil {
		return "", 0, fmt.Errorf("%s: could not execute command: %w", Name, err)
	}

	return tag.String(), tag.RowsAffected(), nil
}

func (c *Connection) execFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		tag, affected, err := c.exec(args)

		return []any{tag, affected, err}, nil
	}
}

func (c *Connection) query(args []any) ([]map[string]any, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("%s: Query expects a string statement", Name)
	}

	statement, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("%s: Query expects a string statement, got %T", Name, args[0])
	}

	var queryArgs []any
	if len(args) > 1 {
		queryArgs, ok = args[1].([]any)
		if !ok {
			return nil, fmt.Errorf("%s: Query expects an array of arguments, got %T", Name, args[1])
		}
	}

	rows, err := c.pool.Query(c.ctx, statement, queryArgs...)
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

func (c *Connection) queryFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		rows, err := c.query(args)

		return []any{rows, err}, nil
	}
}

func (c *Connection) Lookup(name string) (any, bool) {
	switch name {
	case "Ping":
		return c.pingFunc(), true
	case "Exec":
		return c.execFunc(), true
	case "Query":
		return c.queryFunc(), true
	default:
		return nil, false
	}
}
