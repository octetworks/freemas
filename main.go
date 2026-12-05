package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"path"
	"syscall"

	"github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/internal/core"
	"github.com/octetworks/freemas/internal/proc"

	_ "github.com/octetworks/freemas/internal/module/http"
	_ "github.com/octetworks/freemas/internal/module/json"
	_ "github.com/octetworks/freemas/internal/module/log"
	_ "github.com/octetworks/freemas/internal/module/postgres"
)

func main() {
	proc.Run(func() proc.ExitCode {
		config := flag.String("c", "config/main.ptc", "path to Particle configuration")
		flag.Parse()

		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		app := core.New()
		defer app.Shutdown()

		if err := app.Load(ctx); err != nil {
			log.Error().Err(err).Msg("failed to load core")
			return proc.ExitConfig
		}

		if err := app.Run(ctx, os.DirFS(path.Dir(*config)), path.Base(*config)); err != nil {
			log.Error().Err(err).Msg("app run terminated")
			return proc.ExitSoftware
		}

		return proc.ExitOK
	})
}
