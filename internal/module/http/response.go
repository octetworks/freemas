package http

import (
	"fmt"

	"github.com/bytedance/sonic"
	"github.com/octetworks/particle"
	"github.com/valyala/fasthttp"
)

type response struct {
	ctx     *fasthttp.RequestCtx
	written bool
}

func (r *response) write(status int, contentType string, body []byte) {
	if r.written {
		return
	}

	r.ctx.SetStatusCode(status)
	r.ctx.SetContentType(contentType)
	r.ctx.SetBody(body)
	r.written = true
}

func (r *response) writeError(status int, message string) {
	data, err := sonic.Marshal(map[string]any{"error": message})
	if err != nil {
		r.write(status, "text/plain; charset=utf-8", []byte(message))

		return
	}

	r.write(status, "application/json; charset=utf-8", data)
}

func (r *response) jsonFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: Json expects a value", Name)}, nil
		}

		data, err := sonic.Marshal(args[0])
		if err != nil {
			r.writeError(fasthttp.StatusInternalServerError, "could not encode response")

			return nil, nil
		}

		r.write(r.ctx.Response.StatusCode(), "application/json; charset=utf-8", data)

		return nil, nil
	}
}

func (r *response) textFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: Text expects a string", Name)}, nil
		}

		value, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Text expects a string, got %T", Name, args[0])}, nil
		}

		r.write(r.ctx.Response.StatusCode(), "text/plain; charset=utf-8", []byte(value))

		return nil, nil
	}
}

func (r *response) htmlFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: Html expects a string", Name)}, nil
		}

		value, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Html expects a string, got %T", Name, args[0])}, nil
		}

		r.write(r.ctx.Response.StatusCode(), "text/html; charset=utf-8", []byte(value))

		return nil, nil
	}
}

func (r *response) headerFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 2 {
			return []any{fmt.Errorf("%s: Header expects a name and a value", Name)}, nil
		}

		headerName, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Header expects a string name, got %T", Name, args[0])}, nil
		}

		headerValue, ok := args[1].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Header expects a string value, got %T", Name, args[1])}, nil
		}

		r.ctx.Response.Header.Set(headerName, headerValue)

		return nil, nil
	}
}

func (r *response) Lookup(name string) (any, bool) {
	switch name {
	case "Status":
		return int64(r.ctx.Response.StatusCode()), true
	case "Json":
		return r.jsonFunc(), true
	case "Text":
		return r.textFunc(), true
	case "Html":
		return r.htmlFunc(), true
	case "Header":
		return r.headerFunc(), true
	default:
		return nil, false
	}
}

func (r *response) Set(name string, value any) error {
	if name != "Status" {
		return fmt.Errorf("%s: unknown member %q", Name, name)
	}

	status, ok := value.(int64)
	if !ok {
		return fmt.Errorf("%s: response status must be a number, got %T", Name, value)
	}

	r.ctx.SetStatusCode(int(status))

	return nil
}
