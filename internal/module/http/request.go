package http

import (
	"fmt"

	"github.com/octetworks/particle"
	"github.com/valyala/fasthttp"
)

type requestObject struct {
	ctx *fasthttp.RequestCtx
}

func (r *requestObject) headers() map[string]any {
	headers := make(map[string]any)

	for key, value := range r.ctx.Request.Header.All() {
		headers[string(key)] = string(value)
	}

	return headers
}

func (r *requestObject) query() map[string]any {
	query := make(map[string]any)

	for key, value := range r.ctx.QueryArgs().All() {
		query[string(key)] = string(value)
	}

	return query
}

func (r *requestObject) params() map[string]any {
	params := make(map[string]any)

	r.ctx.VisitUserValues(func(key []byte, value any) {
		params[string(key)] = value
	})

	return params
}

func (r *requestObject) paramFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: Param expects a string", Name)}, nil
		}

		key, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Param expects a string, got %T", Name, args[0])}, nil
		}

		value, _ := r.ctx.UserValue(key).(string)

		return []any{value}, nil
	}
}

func (r *requestObject) Lookup(name string) (any, bool) {
	switch name {
	case "Body":
		return string(r.ctx.PostBody()), true
	case "Method":
		return string(r.ctx.Method()), true
	case "Path":
		return string(r.ctx.Path()), true
	case "Headers":
		return particle.NewMap(r.headers()), true
	case "Query":
		return particle.NewMap(r.query()), true
	case "Params":
		return particle.NewMap(r.params()), true
	case "Param":
		return r.paramFunc(), true
	default:
		return nil, false
	}
}
