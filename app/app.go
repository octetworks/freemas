package app

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/internal/dsl"
	_ "github.com/octetworks/freemas/internal/module/log"
	_ "github.com/octetworks/freemas/internal/module/postgres"
	"github.com/octetworks/freemas/sdk"
)

type Config struct {
	Modules []string
	Script  string
}

type host struct {
	dsl     *dsl.DSL
	closers []sdk.Closer
}

func (h *host) close() {
	for i := len(h.closers) - 1; i >= 0; i-- {
		if err := h.closers[i].Close(); err != nil {
			log.Error().Err(err).Msg("could not close module")
		}
	}
}

func Run(ctx context.Context, config Config) error {
	h := &host{
		dsl: dsl.New(),
	}
	defer h.close()

	for _, name := range config.Modules {
		m, err := sdk.Build(ctx, name)
		if err != nil {
			return fmt.Errorf("app: could not build module %s: %w", name, err)
		}

		if closer, ok := m.(sdk.Closer); ok {
			h.closers = append(h.closers, closer)
		}

		if err := h.dsl.RegisterModule(m); err != nil {
			return fmt.Errorf("app: could not register module %s: %w", name, err)
		}
	}

	if err := h.dsl.Init(); err != nil {
		return fmt.Errorf("app: could not init dsl: %w", err)
	}

	return h.dsl.Run("main.js", config.Script)
}
