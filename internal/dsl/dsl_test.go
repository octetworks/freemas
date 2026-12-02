package dsl

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octetworks/freemas/internal/module/http"
	"github.com/octetworks/freemas/internal/module/log"
	"github.com/octetworks/freemas/internal/module/postgres"
)

func TestDSL_Run(t *testing.T) {
	mainJS, err := os.ReadFile("main.js")
	require.NoError(t, err)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pg := postgres.New(ctx)
	httpModule := http.New(ctx)

	t.Cleanup(func() {
		require.NoError(t, httpModule.Close())
		require.NoError(t, pg.Close())
	})

	d := New()

	require.NoError(t, d.RegisterModule(pg))
	require.NoError(t, d.RegisterModule(log.New()))
	require.NoError(t, d.RegisterModule(httpModule))

	require.NoError(t, d.Init())
	require.NoError(t, d.Run("main.js", string(mainJS)))

	<-ctx.Done()
}

func TestDSL_RegisterModuleDuplicate(t *testing.T) {
	d := New()

	require.NoError(t, d.RegisterModule(log.New()))
	require.Error(t, d.RegisterModule(log.New()))
}
