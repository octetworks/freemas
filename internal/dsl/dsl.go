package dsl

import (
	"encoding/json"
	"fmt"

	"github.com/grafana/sobek"

	"github.com/octetworks/freemas/sdk"
)

const moduleFunc = "__freemas_module"

type DSL struct {
	runtime *sobek.Runtime
	modules map[string]sdk.Module
	records map[string]sobek.ModuleRecord
}

func New() *DSL {
	return &DSL{
		runtime: sobek.New(),
		modules: make(map[string]sdk.Module),
		records: make(map[string]sobek.ModuleRecord),
	}
}

func (d *DSL) exports(name string) any {
	m := d.modules[name]

	if exporter, ok := m.(sdk.Exporter); ok {
		return exporter.Exports()
	}

	return m
}

func (d *DSL) resolve(_ any, specifier string) (sobek.ModuleRecord, error) {
	if record, ok := d.records[specifier]; ok {
		return record, nil
	}

	if _, ok := d.modules[specifier]; !ok {
		return nil, fmt.Errorf("dsl: unknown module %s", specifier)
	}

	name, err := json.Marshal(specifier)
	if err != nil {
		return nil, fmt.Errorf("dsl: could not marshal module name %s: %w", specifier, err)
	}

	record, err := sobek.ParseModule(
		specifier,
		fmt.Sprintf("export default %s(%s)", moduleFunc, name),
		d.resolve,
	)
	if err != nil {
		return nil, fmt.Errorf("dsl: could not parse module %s: %w", specifier, err)
	}

	d.records[specifier] = record

	return record, nil
}

func (d *DSL) RegisterModule(m sdk.Module) error {
	name := m.Name()

	if _, ok := d.modules[name]; ok {
		return fmt.Errorf("dsl: module %s is already registered", name)
	}

	d.modules[name] = m

	return nil
}

func (d *DSL) Init() error {
	if err := d.runtime.Set(moduleFunc, d.exports); err != nil {
		return fmt.Errorf("dsl: failed to register modules: %w", err)
	}

	return nil
}

func (d *DSL) Run(name, source string) error {
	record, err := sobek.ParseModule(name, source, d.resolve)
	if err != nil {
		return fmt.Errorf("dsl: could not parse %s: %w", name, err)
	}

	if err = record.Link(); err != nil {
		return fmt.Errorf("dsl: could not link %s: %w", name, err)
	}

	promise := record.Evaluate(d.runtime)
	switch promise.State() {
	case sobek.PromiseStateFulfilled:
		return nil
	case sobek.PromiseStateRejected:
		return fmt.Errorf("dsl: %s failed: %s", name, promise.Result().String())
	case sobek.PromiseStatePending:
		return fmt.Errorf("dsl: %s did not complete", name)
	default:
		return fmt.Errorf("dsl: unexpected promise: %d", promise.State())
	}
}
