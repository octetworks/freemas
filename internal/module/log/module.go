package log

import (
	"context"
	"fmt"

	"github.com/octetworks/particle"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/sdk"
)

const Name = "log"

type Module struct{}

func New() *Module {
	return &Module{}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) format(args []any) string {
	if len(args) == 0 {
		return ""
	}

	format, ok := args[0].(string)
	if !ok {
		return fmt.Sprint(args...)
	}

	if len(args) == 1 {
		return format
	}

	if values, ok := args[1].([]any); ok {
		return fmt.Sprintf(format, values...)
	}

	return fmt.Sprintf(format, args[1:]...)
}

func (m *Module) setLevelFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: SetLevel expects a string", Name)}, nil
		}

		level, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: log level must be a string, got %T", Name, args[0])}, nil
		}

		parsed, err := zerolog.ParseLevel(level)
		if err != nil {
			return []any{err}, nil
		}

		zerolog.SetGlobalLevel(parsed)

		return []any{nil}, nil
	}
}

func (m *Module) logFunc(level zerolog.Level) particle.HostFunc {
	return func(args ...any) ([]any, error) {
		log.Logger.WithLevel(level).Msg(m.format(args))

		return nil, nil
	}
}

func (m *Module) Lookup(name string) (any, bool) {
	switch name {
	case "LevelTrace":
		return "trace", true
	case "LevelDebug":
		return "debug", true
	case "LevelInfo":
		return "info", true
	case "LevelWarn":
		return "warn", true
	case "LevelError":
		return "error", true
	case "SetLevel":
		return m.setLevelFunc(), true
	case "Trace":
		return m.logFunc(zerolog.TraceLevel), true
	case "Debug":
		return m.logFunc(zerolog.DebugLevel), true
	case "Info":
		return m.logFunc(zerolog.InfoLevel), true
	case "Warn":
		return m.logFunc(zerolog.WarnLevel), true
	case "Error":
		return m.logFunc(zerolog.ErrorLevel), true
	default:
		return nil, false
	}
}

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New()
	})
}
