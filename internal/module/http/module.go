package http

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/bytedance/sonic"
	"github.com/fasthttp/router"
	"github.com/rs/zerolog/log"
	"github.com/valyala/fasthttp"

	"github.com/octetworks/freemas/sdk"
)

const Name = "http"

type Handler func(request map[string]any, response map[string]any)

type Listener struct {
	router  *router.Router
	server  *fasthttp.Server
	started bool
}

type Module struct {
	ctx       context.Context
	listeners []*Listener
}

func New(ctx context.Context) *Module {
	return &Module{
		ctx: ctx,
	}
}

func (m *Module) Name() string {
	return Name
}

func (l *Listener) request(ctx *fasthttp.RequestCtx) map[string]any {
	headers := make(map[string]string)
	for key, value := range ctx.Request.Header.All() {
		headers[string(key)] = string(value)
	}

	query := make(map[string]string)
	for key, value := range ctx.QueryArgs().All() {
		query[string(key)] = string(value)
	}

	params := make(map[string]string)
	ctx.VisitUserValues(func(key []byte, value any) {
		params[string(key)] = fmt.Sprint(value)
	})

	return map[string]any{
		"method":  string(ctx.Method()),
		"path":    string(ctx.Path()),
		"body":    string(ctx.PostBody()),
		"headers": headers,
		"query":   query,
		"params":  params,
	}
}

func (l *Listener) write(ctx *fasthttp.RequestCtx, status int, contentType string, body []byte) {
	ctx.SetStatusCode(status)
	ctx.SetContentType(contentType)
	ctx.SetBody(body)
}

func (l *Listener) response(ctx *fasthttp.RequestCtx) map[string]any {
	return map[string]any{
		"json": func(status int, value any) error {
			body, err := sonic.Marshal(value)
			if err != nil {
				return fmt.Errorf("%s: could not marshal json response: %w", Name, err)
			}

			l.write(ctx, status, "application/json; charset=utf-8", body)

			return nil
		},
		"text": func(status int, value string) {
			l.write(ctx, status, "text/plain; charset=utf-8", []byte(value))
		},
		"html": func(status int, value string) {
			l.write(ctx, status, "text/html; charset=utf-8", []byte(value))
		},
		"status": func(status int) {
			ctx.SetStatusCode(status)
		},
	}
}

func (l *Listener) serve(listener net.Listener) {
	if err := l.server.Serve(listener); err != nil {
		log.Error().Err(err).Str("module", Name).Msg("http server error")
	}
}

func (l *Listener) route(method, path string, handler Handler) error {
	if l.started {
		return fmt.Errorf("%s: server is already listening", Name)
	}

	l.router.Handle(method, path, func(ctx *fasthttp.RequestCtx) {
		handler(l.request(ctx), l.response(ctx))
	})

	return nil
}

func (l *Listener) On(method, path string, handler Handler) error {
	return l.route(method, path, handler)
}

func (l *Listener) Get(path string, handler Handler) error {
	return l.route(http.MethodGet, path, handler)
}

func (l *Listener) Post(path string, handler Handler) error {
	return l.route(http.MethodPost, path, handler)
}

func (l *Listener) Put(path string, handler Handler) error {
	return l.route(http.MethodPut, path, handler)
}

func (l *Listener) Patch(path string, handler Handler) error {
	return l.route(http.MethodPatch, path, handler)
}

func (l *Listener) Delete(path string, handler Handler) error {
	return l.route(http.MethodDelete, path, handler)
}

func (l *Listener) Listen(address string) error {
	if l.started {
		return fmt.Errorf("%s: server is already listening", Name)
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("%s: could not listen on %s: %w", Name, address, err)
	}

	l.started = true

	go l.serve(listener)

	return nil
}

func (m *Module) CreateServer() map[string]any {
	l := &Listener{
		router: router.New(),
	}
	l.server = &fasthttp.Server{
		Handler: l.router.Handler,
	}

	m.listeners = append(m.listeners, l)

	return map[string]any{
		"on":     l.On,
		"get":    l.Get,
		"post":   l.Post,
		"put":    l.Put,
		"patch":  l.Patch,
		"delete": l.Delete,
		"listen": l.Listen,
	}
}

func (m *Module) Exports() map[string]any {
	return map[string]any{
		"createServer": m.CreateServer,
		"MethodGet":    http.MethodGet,
		"MethodPost":   http.MethodPost,
		"MethodPut":    http.MethodPut,
		"MethodPatch":  http.MethodPatch,
		"MethodDelete": http.MethodDelete,

		"StatusOK":                   http.StatusOK,
		"StatusCreated":              http.StatusCreated,
		"StatusAccepted":             http.StatusAccepted,
		"StatusNoContent":            http.StatusNoContent,
		"StatusMovedPermanently":     http.StatusMovedPermanently,
		"StatusFound":                http.StatusFound,
		"StatusNotModified":          http.StatusNotModified,
		"StatusTemporaryRedirect":    http.StatusTemporaryRedirect,
		"StatusPermanentRedirect":    http.StatusPermanentRedirect,
		"StatusBadRequest":           http.StatusBadRequest,
		"StatusUnauthorized":         http.StatusUnauthorized,
		"StatusForbidden":            http.StatusForbidden,
		"StatusNotFound":             http.StatusNotFound,
		"StatusMethodNotAllowed":     http.StatusMethodNotAllowed,
		"StatusConflict":             http.StatusConflict,
		"StatusUnsupportedMediaType": http.StatusUnsupportedMediaType,
		"StatusUnprocessableEntity":  http.StatusUnprocessableEntity,
		"StatusTooManyRequests":      http.StatusTooManyRequests,
		"StatusInternalServerError":  http.StatusInternalServerError,
		"StatusNotImplemented":       http.StatusNotImplemented,
		"StatusBadGateway":           http.StatusBadGateway,
		"StatusServiceUnavailable":   http.StatusServiceUnavailable,
		"StatusGatewayTimeout":       http.StatusGatewayTimeout,
	}
}

func (m *Module) Close() error {
	for _, l := range m.listeners {
		if !l.started {
			continue
		}

		if err := l.server.Shutdown(); err != nil {
			log.Error().Err(err).Str("module", Name).Msg("error closing http server")
		}
	}

	return nil
}

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New(ctx)
	})
}
