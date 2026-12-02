package memory

import (
	"testing"
)

const (
	bytePoolMaxSize = 1 << bytePoolMaxClass
	bytePoolTooBig  = bytePoolMaxSize + 1
)

var bytePoolCases = []struct {
	size     int
	capacity int
}{
	{1, 1},
	{512, 512},
	{513, 1 << 10},
	{1500, 1 << 11},
	{4 << 10, 4 << 10},
	{bytePoolMaxSize, bytePoolMaxSize},
}

func TestBytePoolGet(t *testing.T) {
	pool := NewBytePool()

	for _, tc := range bytePoolCases {
		b := pool.Get(tc.size)

		if len(b) != tc.size || cap(b) != tc.capacity {
			t.Fatalf("Get(%d) returned buffer with len %d and cap %d, want cap %d", tc.size, len(b), cap(b), tc.capacity)
		}

		b[0], b[tc.size-1] = 0xAB, 0xCD
	}

	for _, size := range []int{0, -1} {
		if b := pool.Get(size); b != nil {
			t.Fatalf("Get(%d) returned buffer with len %d, want nil", size, len(b))
		}
	}

	if b := pool.Get(bytePoolTooBig); len(b) != bytePoolTooBig || cap(b) != bytePoolTooBig {
		t.Fatalf("Get(%d) returned buffer with len %d and cap %d, want exact size", bytePoolTooBig, len(b), cap(b))
	}
}

func TestBytePoolPut(t *testing.T) {
	pool := NewBytePool()

	for _, tc := range bytePoolCases {
		pool.Put(pool.Get(tc.size)[:tc.size/2])

		b := pool.Get(tc.size)

		if len(b) != tc.size || cap(b) < tc.size {
			t.Fatalf("Get(%d) after Put returned buffer with len %d and cap %d", tc.size, len(b), cap(b))
		}
	}

	pool.Put(make([]byte, bytePoolTooBig))

	if b := pool.Get(bytePoolMaxSize); len(b) != bytePoolMaxSize || cap(b) < bytePoolMaxSize {
		t.Fatalf("Get(%d) returned buffer with len %d and cap %d", bytePoolMaxSize, len(b), cap(b))
	}
}
