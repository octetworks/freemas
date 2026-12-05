package main

import (
	"context"
	"flag"
	"os"
	"path"
	"syscall"

	"github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/internal/core"
	"github.com/octetworks/freemas/internal/process"

	_ "github.com/octetworks/freemas/internal/module/http"
	_ "github.com/octetworks/freemas/internal/module/json"
	_ "github.com/octetworks/freemas/internal/module/log"
	_ "github.com/octetworks/freemas/internal/module/postgres"
)

func main() {
	process.New().Run(func(ctx context.Context, signals *process.Signals) process.ExitCode {
		config := flag.String("c", "config/main.ptc", "path to Particle configuration")
		flag.Parse()

		configDir := os.DirFS(path.Dir(*config))
		configEntrypoint := path.Base(*config)

		app := core.New(configDir, configEntrypoint)
		defer app.Shutdown()

		if err := app.Load(ctx); err != nil {
			log.Error().Err(err).Msg("failed to load core")
			return process.ExitConfig
		}

		if err := app.Configure(); err != nil {
			log.Error().Err(err).Msg("core configuration failed")
			return process.ExitConfig
		}

		signals.OnSignal(syscall.SIGHUP, app.Reload)

		log.Info().Msg("loaded core")

		if err := app.Run(ctx); err != nil {
			log.Error().Err(err).Msg("app run terminated")
			return process.ExitSoftware
		}

		return process.ExitOK
	})
}
