package dsl

import (
	"encoding/json"
	"fmt"

	"github.com/grafana/sobek"

	"github.com/octetworks/freemas/internal/module"
)

const moduleFunc = "__freemas_module"

type DSL struct {
	runtime *sobek.Runtime
	modules map[string]module.NamedModule
	records map[string]sobek.ModuleRecord
}

func New() *DSL {
	return &DSL{
		runtime: sobek.New(),
		modules: make(map[string]module.NamedModule),
		records: make(map[string]sobek.ModuleRecord),
	}
}

func (d *DSL) exports(name string) any {
	m := d.modules[name]

	if exporter, ok := m.(module.Exporter); ok {
		return exporter.Exports()
	}

	return m
}

func (d *DSL) resolve(_ any, specifier string) (sobek.ModuleRecord, error) {
	if record, ok := d.records[specifier]; ok {
		return record, nil
	}

	if _, ok := d.modules[specifier]; !ok {
		return nil, fmt.Errorf("dsl: unknown module %q", specifier)
	}

	name, err := json.Marshal(specifier)
	if err != nil {
		return nil, fmt.Errorf("dsl: could not marshal module name %q: %w", specifier, err)
	}

	record, err := sobek.ParseModule(
		specifier,
		fmt.Sprintf("export default %s(%s)", moduleFunc, name),
		d.resolve,
	)
	if err != nil {
		return nil, fmt.Errorf("dsl: could not parse module %q: %w", specifier, err)
	}

	d.records[specifier] = record

	return record, nil
}

func (d *DSL) RegisterModule(m module.NamedModule) {
	d.modules[m.Name()] = m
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
		return fmt.Errorf("dsl: could not parse %q: %w", name, err)
	}

	if err = record.Link(); err != nil {
		return fmt.Errorf("dsl: could not link %q: %w", name, err)
	}

	promise := record.Evaluate(d.runtime)
	switch promise.State() {
	case sobek.PromiseStateFulfilled:
		return nil
	case sobek.PromiseStateRejected:
		return fmt.Errorf("dsl: %q failed: %s", name, promise.Result().String())
	case sobek.PromiseStatePending:
		return fmt.Errorf("dsl: %q did not complete", name)
	default:
		return fmt.Errorf("dsl: unexpected promise: %d", promise.State())
	}
}
