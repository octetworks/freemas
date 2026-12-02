package memory

import (
	"math/bits"
	"sync"
)

// bytePoolMaxClass is the exponent of the biggest pooled buffer: 1 << 16, that
// is 64 KiB. Longer buffers are allocated on demand and are never pooled, so
// the pool does not hold on to the memory of huge responses. Keeping the limit
// a power of two makes its class reachable both from get and from put.
const bytePoolMaxClass = 16

// bytePoolClasses is the number of size classes: one per power of two, from
// 1 B to 64 KiB.
const bytePoolClasses = bytePoolMaxClass + 1

// BytePool reuses byte buffers of various sizes. A request is served from the
// size class of the nearest power of two that fits it, so a small read never
// takes a buffer of a huge response.
//
// Buffers are not cleared before they are handed out: a reused buffer keeps
// the data of its previous use, callers must not rely on its contents.
//
// A buffer obtained from Get belongs to the caller until Put. It must be put
// at most once, must not be used after Put and must not be put while another
// goroutine still reads it.
type BytePool struct {
	pools [bytePoolClasses]*sync.Pool
	refs  *sync.Pool
}

// bytesRef boxes a buffer. A []byte cannot be put into a sync.Pool without
// allocating a slice header on every put, the box lets the pool reuse the
// header instead.
type bytesRef struct {
	buf []byte
}

func NewBytePool() *BytePool {
	p := &BytePool{
		refs: new(sync.Pool),
	}

	for class := range p.pools {
		p.pools[class] = new(sync.Pool)
	}

	return p
}

// Get returns a buffer with length exactly size, e.g. reads into it can rely
// on n, err := conn.Read(buf).
//
// The buffer comes from the size class of the nearest power of two that fits
// size, so its capacity is at least size, but not necessarily a power of two:
// Put stores buffers with whatever capacity they have. Size above 64 KiB is
// allocated every time and is not pooled. Get returns nil for non-positive
// sizes.
func (p *BytePool) Get(size int) []byte {
	if size <= 0 {
		return nil
	}

	if size > 1<<bytePoolMaxClass {
		return make([]byte, size)
	}

	class := bits.Len(uint(size - 1))

	if ref, ok := p.pools[class].Get().(*bytesRef); ok {
		b := ref.buf[:size]
		ref.buf = nil

		p.refs.Put(ref)

		return b
	}

	return make([]byte, 1<<class)[:size]
}

// Put returns a buffer to the size class of its capacity, so a buffer served by
// Get comes back to the class it was taken from. Buffers above 64 KiB and
// buffers without capacity are dropped.
func (p *BytePool) Put(b []byte) {
	capacity := cap(b)

	if capacity == 0 || capacity > 1<<bytePoolMaxClass {
		return
	}

	ref, _ := p.refs.Get().(*bytesRef)
	if ref == nil {
		ref = new(bytesRef)
	}

	ref.buf = b

	p.pools[bits.Len(uint(capacity))-1].Put(ref)
}
