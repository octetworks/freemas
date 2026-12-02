package log

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"

	"github.com/octetworks/freemas/sdk"
)

const Name = "log"

func init() {
	sdk.Register(Name, func(context.Context) sdk.Module {
		return New()
	})
}

var supportedFormats = map[Format]bool{
	FormatJSON: true,
	FormatText: true,
}

var timeFormatMapping = map[TimeFormat]string{
	TimeFormatUnix:        zerolog.TimeFormatUnix,
	TimeFormatUnixMs:      zerolog.TimeFormatUnixMs,
	TimeFormatUnixMicro:   zerolog.TimeFormatUnixMicro,
	TimeFormatUnixNano:    zerolog.TimeFormatUnixNano,
	TimeFormatRFC3339:     time.RFC3339,
	TimeFormatRFC3339Nano: time.RFC3339Nano,
}

var formatReplacer = strings.NewReplacer(
	"%+v", "%v",
	"%#v", "%v",
	"%t", "%v",
	"%T", "%v",
	"%b", "%v",
	"%c", "%v",
	"%e", "%v",
	"%E", "%v",
	"%f", "%v",
	"%F", "%v",
	"%g", "%v",
	"%G", "%v",
	"%o", "%v",
	"%O", "%v",
	"%p", "%v",
	"%q", "%v",
	"%x", "%v",
	"%X", "%v",
	"%U", "%v",
)

type Level string

func (l Level) String() string {
	return string(l)
}

const (
	// LevelTrace is the value used for the trace level field.
	LevelTrace Level = "trace"
	// LevelDebug is the value used for the debug level field.
	LevelDebug Level = "debug"
	// LevelInfo is the value used for the info level field.
	LevelInfo Level = "info"
	// LevelWarn is the value used for the warn level field.
	LevelWarn Level = "warn"
	// LevelError is the value used for the error level field.
	LevelError Level = "error"
)

type TimeFormat string

func (f TimeFormat) String() string {
	return string(f)
}

const (
	// TimeFormatUnix is the unix timestamp format.
	TimeFormatUnix TimeFormat = "unix"
	// TimeFormatUnixMs is the unix timestamp format in milliseconds.
	TimeFormatUnixMs TimeFormat = "unix_ms"
	// TimeFormatUnixMicro is the unix timestamp format in microseconds.
	TimeFormatUnixMicro TimeFormat = "unix_us"
	// TimeFormatUnixNano is the unix timestamp format in nanoseconds.
	TimeFormatUnixNano TimeFormat = "unix_ns"
	// TimeFormatRFC3339 is the RFC 3339 time format.
	TimeFormatRFC3339 TimeFormat = "rfc3339"
	// TimeFormatRFC3339Nano is the RFC 3339 time format with nanoseconds.
	TimeFormatRFC3339Nano TimeFormat = "rfc3339_nano"
)

type Format string

func (f Format) String() string {
	return string(f)
}

const (
	// FormatJSON is the JSON log format.
	FormatJSON Format = "json"
	// FormatText is the human-readable text log format.
	FormatText Format = "text"
)

type Module struct {
	logger     zerolog.Logger
	level      zerolog.Level
	format     Format
	timeFormat TimeFormat
}

func New() *Module {
	m := &Module{
		level:      zlog.Logger.GetLevel(),
		format:     FormatJSON,
		timeFormat: TimeFormatRFC3339,
	}

	m.apply()

	return m
}

func (m *Module) consoleWriter() zerolog.ConsoleWriter {
	writer := zerolog.ConsoleWriter{
		Out:     os.Stdout,
		NoColor: true,
	}

	switch m.timeFormat {
	case TimeFormatRFC3339:
		writer.TimeFormat = time.RFC3339
	case TimeFormatRFC3339Nano:
		writer.TimeFormat = time.RFC3339Nano
	default:
		writer.FormatTimestamp = func(value any) string {
			return fmt.Sprint(value)
		}
	}

	return writer
}

func (m *Module) zerologTimeFormat() string {
	return timeFormatMapping[m.timeFormat]
}

func (m *Module) apply() {
	zerolog.TimeFieldFormat = m.zerologTimeFormat()

	m.logger = zlog.Logger.Level(m.level)

	switch m.format {
	case FormatText:
		m.logger = m.logger.Output(m.consoleWriter())
	case FormatJSON:
		m.logger = m.logger.Output(os.Stdout)
	}
}

func (m *Module) safeArg(arg any) any {
	if arg == nil {
		return "null"
	}

	switch v := arg.(type) {
	case string:
		return v
	case bool:
		return fmt.Sprint(v)
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return v
	case float32, float64:
		return fmt.Sprint(v)
	case time.Time:
		return v.Format(time.RFC3339)
	case error:
		return v.Error()
	case []byte:
		return fmt.Sprintf("<bytes:%d>", len(v))
	default:
		return "<unsupported>"
	}
}

func (m *Module) sprintf(format string, args ...any) string {
	for i, arg := range args {
		args[i] = m.safeArg(arg)
	}

	return fmt.Sprintf(formatReplacer.Replace(format), args...)
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) SetLevel(level Level) error {
	logLevel, err := zerolog.ParseLevel(level.String())
	if err != nil {
		return err
	}

	m.level = logLevel
	m.apply()

	return nil
}

func (m *Module) SetTimeFormat(format TimeFormat) error {
	if _, ok := timeFormatMapping[format]; !ok {
		return fmt.Errorf("%s: unknown time format %s", Name, format)
	}

	m.timeFormat = format
	m.apply()

	return nil
}

func (m *Module) SetFormat(format Format) error {
	if !supportedFormats[format] {
		return fmt.Errorf("%s: unknown log format %s", Name, format)
	}

	m.format = format
	m.apply()

	return nil
}

func (m *Module) Trace(msg string) {
	m.logger.Trace().Msg(msg)
}

func (m *Module) Tracef(format string, args ...any) {
	m.logger.Trace().Msg(m.sprintf(format, args...))
}

func (m *Module) Debug(msg string) {
	m.logger.Debug().Msg(msg)
}

func (m *Module) Debugf(format string, args ...any) {
	m.logger.Debug().Msg(m.sprintf(format, args...))
}

func (m *Module) Info(msg string) {
	m.logger.Info().Msg(msg)
}

func (m *Module) Infof(format string, args ...any) {
	m.logger.Info().Msg(m.sprintf(format, args...))
}

func (m *Module) Warn(msg string) {
	m.logger.Warn().Msg(msg)
}

func (m *Module) Warnf(format string, args ...any) {
	m.logger.Warn().Msg(m.sprintf(format, args...))
}

func (m *Module) Error(msg string) {
	m.logger.Error().Msg(msg)
}

func (m *Module) Errorf(format string, args ...any) {
	m.logger.Error().Msg(m.sprintf(format, args...))
}

func (m *Module) Exports() map[string]any {
	return map[string]any{
		"LevelTrace": LevelTrace.String(),
		"LevelDebug": LevelDebug.String(),
		"LevelInfo":  LevelInfo.String(),
		"LevelWarn":  LevelWarn.String(),
		"LevelError": LevelError.String(),

		"TimeFormatUnix":        TimeFormatUnix.String(),
		"TimeFormatUnixMs":      TimeFormatUnixMs.String(),
		"TimeFormatUnixMicro":   TimeFormatUnixMicro.String(),
		"TimeFormatUnixNano":    TimeFormatUnixNano.String(),
		"TimeFormatRFC3339":     TimeFormatRFC3339.String(),
		"TimeFormatRFC3339Nano": TimeFormatRFC3339Nano.String(),

		"FormatJSON": FormatJSON.String(),
		"FormatText": FormatText.String(),

		"setLevel":      m.SetLevel,
		"setTimeFormat": m.SetTimeFormat,
		"setFormat":     m.SetFormat,
		"trace":         m.Trace,
		"tracef":        m.Tracef,
		"debug":         m.Debug,
		"debugf":        m.Debugf,
		"info":          m.Info,
		"infof":         m.Infof,
		"warn":          m.Warn,
		"warnf":         m.Warnf,
		"error":         m.Error,
		"errorf":        m.Errorf,
	}
}
