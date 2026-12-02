# FreeMAS

Free Messaging Application Server

An experimental repository for developing a programmable SMS message processing server.

The idea is a server whose behavior is defined by scripts. Modules (PostgreSQL, logging, SMPP, and others) expose their
APIs to a DSL, while JavaScript scenarios configure connections and describe message processing.

The project is in an active experimental stage. Module structure, the DSL, and public APIs may change without backward
compatibility.

## Modules

Modules are registered at compile time through the public SDK:

```go
package echo

import (
	"context"

	"github.com/octetworks/freemas/sdk"
)

func init() {
	sdk.Register("echo", func(context.Context) sdk.Module {
		return &Module{}
	})
}

type Module struct{}

func (m *Module) Name() string {
	return "echo"
}

func (m *Module) Exports() map[string]any {
	return map[string]any{
		"echo": func(msg string) string {
			return msg
		},
	}
}
```

A custom server imports `app` and the module package:

```go
package main

import (
	"context"

	"github.com/octetworks/freemas/app"
	_ "github.com/example/freemas-echo"
)

func main() {
	err := app.Run(context.Background(), app.Config{
		Modules: []string{"echo"},
		Script:  `import echo from "echo"; echo.echo("hello");`,
	})
	if err != nil {
		panic(err)
	}
}
```

The built-in `log` and `postgres` modules are registered by `app`. A complete example lives in
[`examples/custom`](examples/custom) and [`examples/echo`](examples/echo).
