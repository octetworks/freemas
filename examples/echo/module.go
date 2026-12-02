package echo

import (
	"context"

	"github.com/octetworks/freemas/sdk"
)

const Name = "echo"

func init() {
	sdk.Register(Name, func(context.Context) sdk.Module {
		return &Module{}
	})
}

type Module struct{}

func (m *Module) Name() string {
	return Name
}

func (m *Module) Exports() map[string]any {
	return map[string]any{
		"echo": func(msg string) string {
			return msg
		},
	}
}
