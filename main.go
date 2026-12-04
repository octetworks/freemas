package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/octetworks/particle"
	"github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/internal/module/http"
	"github.com/octetworks/freemas/internal/module/json"
	logmodule "github.com/octetworks/freemas/internal/module/log"
	"github.com/octetworks/freemas/internal/module/postgres"
	"github.com/octetworks/freemas/internal/proc"
)

func main() {
	proc.Run(func() proc.ExitCode {
		configPath := flag.String("config", "config/main.ptc", "path to Particle configuration")
		flag.Parse()

		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		logModule := logmodule.New()
		postgresModule := postgres.New(ctx)
		httpModule := http.New()
		jsonModule := json.New()

		defer func() {
			if err := httpModule.Close(); err != nil {
				log.Error().Err(err).Msg("could not close http module")
			}

			if err := postgresModule.Close(); err != nil {
				log.Error().Err(err).Msg("could not close postgres module")
			}
		}()

		compiler := particle.NewCompiler(os.DirFS(filepath.Dir(*configPath)), filepath.Base(*configPath))
		if err := compiler.RegisterModules(logModule, postgresModule, httpModule, jsonModule); err != nil {
			log.Error().Err(err).Msg("could not register modules")
			return proc.ExitErr
		}

		program, err := compiler.Compile()
		if err != nil {
			log.Error().Err(err).Msg("could not compile configuration")
			return proc.ExitErr
		}

		if err = program.Configure(); err != nil {
			log.Error().Err(err).Msg("could not configure program")
			return proc.ExitErr
		}

		if err = httpModule.Run(ctx); err != nil {
			log.Error().Err(err).Msg("could not run http module")
			return proc.ExitErr
		}

		return proc.ExitOK
	})
}
