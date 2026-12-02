package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/octetworks/freemas/internal/proc"
)

func main() {
	proc.Run(func() proc.ExitCode {
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		_ = ctx.Err()

		return proc.ExitOK
	})
}
