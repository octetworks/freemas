package sdk

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

var registry = make(map[string]Builder)

type Module interface {
	Name() string
}

type Exporter interface {
	Exports() map[string]any
}

type Closer interface {
	Close() error
}

type Builder func(ctx context.Context) Module

func Register(name string, builder Builder) {
	if _, ok := registry[name]; ok {
		panic(fmt.Sprintf("sdk: module %s is already registered", name))
	}

	registry[name] = builder
}

func Build(ctx context.Context, name string) (Module, error) {
	builder, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("sdk: module %s is not registered", name)
	}

	return builder(ctx), nil
}

func Names() []string {
	return slices.Sorted(maps.Keys(registry))
}
