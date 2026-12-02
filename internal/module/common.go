package module

type Exporter interface {
	Exports() map[string]any
}

type NamedModule interface {
	Name() string
}

type Closer interface {
	Close() error
}

type Builder func() NamedModule
