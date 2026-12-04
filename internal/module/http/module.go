package http

import (
	"context"
	"sync"

	"github.com/fasthttp/router"
	"github.com/octetworks/particle"
	"github.com/valyala/fasthttp"
)

const Name = "http"

type Module struct {
	mtx     sync.Mutex
	servers []*Server
}

func New() *Module {
	return &Module{}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) serverFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		m.mtx.Lock()
		defer m.mtx.Unlock()

		server := &Server{
			router: router.New(),
		}

		m.servers = append(m.servers, server)

		return []any{server}, nil
	}
}

func (m *Module) Lookup(name string) (any, bool) {
	switch name {
	case "Server":
		return m.serverFunc(), true
	case "MethodGet":
		return fasthttp.MethodGet, true
	case "MethodPost":
		return fasthttp.MethodPost, true
	case "MethodPut":
		return fasthttp.MethodPut, true
	case "MethodPatch":
		return fasthttp.MethodPatch, true
	case "MethodDelete":
		return fasthttp.MethodDelete, true
	case "StatusOK":
		return int64(fasthttp.StatusOK), true
	case "StatusCreated":
		return int64(fasthttp.StatusCreated), true
	case "StatusAccepted":
		return int64(fasthttp.StatusAccepted), true
	case "StatusNoContent":
		return int64(fasthttp.StatusNoContent), true
	case "StatusBadRequest":
		return int64(fasthttp.StatusBadRequest), true
	case "StatusUnauthorized":
		return int64(fasthttp.StatusUnauthorized), true
	case "StatusForbidden":
		return int64(fasthttp.StatusForbidden), true
	case "StatusNotFound":
		return int64(fasthttp.StatusNotFound), true
	case "StatusConflict":
		return int64(fasthttp.StatusConflict), true
	case "StatusInternalServerError":
		return int64(fasthttp.StatusInternalServerError), true
	default:
		return nil, false
	}
}

func (m *Module) Run(ctx context.Context) error {
	for _, server := range m.servers {
		if err := server.start(); err != nil {
			return err
		}
	}

	<-ctx.Done()

	return nil
}

func (m *Module) Close() error {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	for _, server := range m.servers {
		if err := server.close(); err != nil {
			return err
		}
	}

	return nil
}
