package http

import (
	"fmt"
	"net"
	"sync"

	"github.com/fasthttp/router"
	"github.com/octetworks/particle"
	"github.com/rs/zerolog/log"
	"github.com/valyala/fasthttp"
)

type Server struct {
	mtx     sync.Mutex
	router  *router.Router
	server  *fasthttp.Server
	address string
	started bool
}

func (s *Server) serveRequest(ctx *fasthttp.RequestCtx, callback particle.Callable) {
	request := &requestObject{ctx: ctx}
	resp := &response{ctx: ctx}

	if _, err := callback.Call(request, resp); err != nil {
		log.Error().Err(err).Str("module", Name).Msg("http callback error")
		resp.writeError(fasthttp.StatusInternalServerError, "internal server error")

		return
	}

	if !resp.written {
		resp.writeError(fasthttp.StatusInternalServerError, "empty response")
	}
}

func (s *Server) route(method, path string, callback particle.Callable) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	if s.started {
		return fmt.Errorf("%s: server is already listening", Name)
	}

	s.router.Handle(method, path, func(ctx *fasthttp.RequestCtx) {
		s.serveRequest(ctx, callback)
	})

	return nil
}

func (s *Server) routeArgs(method string, args []any) error {
	if len(args) < 2 {
		return fmt.Errorf("%s: %s expects a path and a callback", Name, method)
	}

	path, ok := args[0].(string)
	if !ok {
		return fmt.Errorf("%s: %s expects a string path, got %T", Name, method, args[0])
	}

	callback, ok := args[1].(particle.Callable)
	if !ok {
		return fmt.Errorf("%s: %s expects a callback, got %T", Name, method, args[1])
	}

	return s.route(method, path, callback)
}

func (s *Server) serve(listener net.Listener) {
	if err := s.server.Serve(listener); err != nil {
		log.Error().Err(err).Str("module", Name).Msg("http server error")
	}
}

func (s *Server) start() error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	if s.address == "" {
		return fmt.Errorf("%s: server address is not set", Name)
	}

	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("%s: could not listen on %s: %w", Name, s.address, err)
	}

	s.server = &fasthttp.Server{Handler: s.router.Handler}
	s.started = true

	go s.serve(listener)

	return nil
}

func (s *Server) configure(address string) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	if s.address != "" {
		return fmt.Errorf("%s: server address is already set", Name)
	}

	s.address = address

	return nil
}

func (s *Server) close() error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	if !s.started {
		return nil
	}

	s.started = false

	if err := s.server.Shutdown(); err != nil {
		return fmt.Errorf("%s: could not stop server: %w", Name, err)
	}

	return nil
}

func (s *Server) onFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 3 {
			return []any{fmt.Errorf("%s: On expects a method, a path and a callback", Name)}, nil
		}

		method, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: On expects a string method, got %T", Name, args[0])}, nil
		}

		path, ok := args[1].(string)
		if !ok {
			return []any{fmt.Errorf("%s: On expects a string path, got %T", Name, args[1])}, nil
		}

		callback, ok := args[2].(particle.Callable)
		if !ok {
			return []any{fmt.Errorf("%s: On expects a callback, got %T", Name, args[2])}, nil
		}

		return []any{s.route(method, path, callback)}, nil
	}
}

func (s *Server) routeFunc(method string) particle.HostFunc {
	return func(args ...any) ([]any, error) {
		return []any{s.routeArgs(method, args)}, nil
	}
}

func (s *Server) listenFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: Listen expects a string address", Name)}, nil
		}

		address, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Listen expects a string address, got %T", Name, args[0])}, nil
		}

		return []any{s.configure(address)}, nil
	}
}

func (s *Server) Lookup(name string) (any, bool) {
	switch name {
	case "On":
		return s.onFunc(), true
	case "Get":
		return s.routeFunc(fasthttp.MethodGet), true
	case "Post":
		return s.routeFunc(fasthttp.MethodPost), true
	case "Put":
		return s.routeFunc(fasthttp.MethodPut), true
	case "Patch":
		return s.routeFunc(fasthttp.MethodPatch), true
	case "Delete":
		return s.routeFunc(fasthttp.MethodDelete), true
	case "Listen":
		return s.listenFunc(), true
	case "Address":
		return s.address, true
	default:
		return nil, false
	}
}
