package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/internal/proc"
)

func main() {
	proc.Run(func() proc.ExitCode {
		zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
		zerolog.SetGlobalLevel(zerolog.DebugLevel)

		log.Logger = zerolog.New(os.Stdout).With().
			Timestamp().
			Caller().
			Logger()

		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		_ = ctx.Err()

		return proc.ExitOK
	})
}
