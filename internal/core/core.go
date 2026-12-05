package core

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/octetworks/particle"

	"github.com/octetworks/freemas/sdk"
)

type Core struct {
	modules []sdk.Module
}

func New() *Core {
	return &Core{
		modules: make([]sdk.Module, 0, sdk.ModuleCount()),
	}
}

func (c *Core) Load(ctx context.Context) error {
	for _, name := range sdk.Modules() {
		module, err := sdk.Build(ctx, name)
		if err != nil {
			return fmt.Errorf("load core module failed %s: %w", name, err)
		}

		c.modules = append(c.modules, module)
	}

	return nil
}

func (c *Core) Run(ctx context.Context, configFS fs.FS, entrypoint string) error {
	compiler := particle.NewCompiler()

	for _, module := range c.modules {
		if err := compiler.RegisterModule(module); err != nil {
			return fmt.Errorf("register core module failed %s: %w", module.Name(), err)
		}
	}

	program, err := compiler.Compile(configFS, entrypoint)
	if err != nil {
		return fmt.Errorf("compile core config failed: %w", err)
	}

	if err = program.Configure(); err != nil {
		return fmt.Errorf("core configure failed: %w", err)
	}

	for _, module := range c.modules {
		if initializer, ok := module.(sdk.Initializer); ok {
			if err = initializer.Init(); err != nil {
				return fmt.Errorf("core module %q init failed: %w", module.Name(), err)
			}
		}
	}

	<-ctx.Done()

	if !errors.Is(context.Canceled, ctx.Err()) {
		return fmt.Errorf("core failed: %w", ctx.Err())
	}

	return nil
}

func (c *Core) Shutdown() {
	for _, module := range c.modules {
		if closer, ok := module.(sdk.Closer); ok {
			closer.Close()
		}
	}
}
