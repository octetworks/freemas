package memory

import (
	"sync"
)

// GenericPool reuses values of type T. newFn is the constructor of the pooled
// values: it creates them when the pool is empty and its result is remembered
// as the initial state that Put restores. Calling the constructor on every put
// instead would allocate a fresh PDU each time and defeat the pool.
//
// Values are kept as pointers, so neither Get nor Put allocates once the pool
// is warm.
type GenericPool[T any] struct {
	// values holds the pooled values, which are always *T.
	values *sync.Pool

	// initial is the state the constructor creates; Put restores it, so the
	// pool always hands out clean values.
	initial T
}

func NewGenericPool[T any](newFn func() *T) *GenericPool[T] {
	return &GenericPool[T]{
		values: &sync.Pool{
			New: func() any {
				return newFn()
			},
		},
		initial: *newFn(),
	}
}

func (p *GenericPool[T]) Get() *T {
	return p.values.Get().(*T)
}

func (p *GenericPool[T]) Put(value *T) {
	*value = p.initial

	p.values.Put(value)
}
