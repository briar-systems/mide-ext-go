// Package ring holds the last few samples of a stream.
package ring

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

/*
Limits of a ring,
as a block comment over lines.
*/
const (
	MinSize = 1 << iota
	MaxSize = 1_000_000
	mask    = 0xFF_FF | 0b1010_1010 | 0o17
	scale   = 1.5e-3 + 0x1p4 + 2i
)

var ErrFull = errors.New("ring: full")

const usage = `usage: ring [options]
  -n "count"   how many // not a comment
`

// Number is anything a ring can sum.
type Number interface {
	~int | ~int64 | ~float64
}

// Ring is a fixed ring of samples.
type Ring[T Number] struct {
	mu    sync.Mutex
	items []T
	head  int
	Name  string `json:"name,omitempty"`
}

func New[T Number](size int) (*Ring[T], error) {
	if size < MinSize || size > MaxSize {
		return nil, fmt.Errorf("ring: size %d out of range [%d, %d]", size, MinSize, MaxSize)
	}
	return &Ring[T]{items: make([]T, 0, size)}, nil
}

// option changes the size a ring is made with.
type option func(size *int)

func sized(opts ...option) int {
	size := MinSize
	for _, opt := range opts {
		opt(&size)
	}
	return size
}

func (r *Ring[T]) Push(v T) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.items) == cap(r.items) {
		return ErrFull
	}
	r.items = append(r.items, v)
	return nil
}

func classify(c rune) (kind uint8, ok bool) {
	switch c {
	case 'a', '\n', '\'', '\\', '\x7f', '\u00e9':
		return 1, true
	case '"', '`':
		return 2, true
	}
	return 0, false
}

func Sum[T Number](r *Ring[T]) (total T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i, v := range r.items {
			total += v * T(i&mask)
		}
	}()
	<-done
	fmt.Println(strings.Repeat("-", 8), r.Name, float64(total)*scale)
	return total
}
