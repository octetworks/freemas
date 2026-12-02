package dsl

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octetworks/freemas/internal/module/log"
	"github.com/octetworks/freemas/internal/module/postgres"
)

func TestDSL_Run(t *testing.T) {
	mainJS, err := os.ReadFile("main.js")
	require.NoError(t, err)

	ctx := context.Background()

	pg := postgres.New(ctx)

	t.Cleanup(func() {
		require.NoError(t, pg.Close())
	})

	d := New()

	require.NoError(t, d.RegisterModule(pg))
	require.NoError(t, d.RegisterModule(log.New()))

	require.NoError(t, d.Init())
	require.NoError(t, d.Run("main.js", string(mainJS)))
}

func TestDSL_RegisterModuleDuplicate(t *testing.T) {
	d := New()

	require.NoError(t, d.RegisterModule(log.New()))
	require.Error(t, d.RegisterModule(log.New()))
}
