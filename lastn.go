// Package lastn keeps the last n elements added to it, of any type.
//
// A Cache is a fixed-size ring buffer: once it is full, each Add drops the
// oldest element. All methods are safe for concurrent use.
package lastn

import (
	"fmt"
	"sync"
)

// Cache holds the most recent elements added to it, up to a fixed maximum.
// Create one with New; the zero value is not usable.
type Cache[T any] struct {
	mu          sync.RWMutex
	maxElements int
	buf         []T // grows up to maxElements, then is reused as a ring
	start       int // index in buf of the oldest element once buf is full
}

// New returns an empty Cache that keeps at most maxElements elements.
// It panics if maxElements is less than 1.
func New[T any](maxElements int) *Cache[T] {
	if maxElements < 1 {
		panic(fmt.Sprintf("lastn: maxElements must be at least 1, got %d", maxElements))
	}
	return &Cache[T]{maxElements: maxElements}
}

// Add appends element to the cache. If the cache is full, the oldest
// element is dropped. Add runs in constant time.
func (c *Cache[T]) Add(element T) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.buf) < c.maxElements {
		c.buf = append(c.buf, element)
		return
	}
	c.buf[c.start] = element
	c.start = (c.start + 1) % c.maxElements
}

// Elements returns a copy of the cached elements, oldest first.
// Later calls to Add do not change the returned slice.
func (c *Cache[T]) Elements() []T {
	c.mu.RLock()
	defer c.mu.RUnlock()

	n := len(c.buf)
	out := make([]T, n)
	for i := range out {
		out[i] = c.buf[(c.start+i)%n]
	}
	return out
}

// ElementsReversed returns a copy of the cached elements, newest first.
// Later calls to Add do not change the returned slice.
func (c *Cache[T]) ElementsReversed() []T {
	c.mu.RLock()
	defer c.mu.RUnlock()

	n := len(c.buf)
	out := make([]T, n)
	for i := range out {
		out[i] = c.buf[(c.start+n-1-i)%n]
	}
	return out
}

// Len returns the number of elements currently in the cache.
func (c *Cache[T]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.buf)
}

// MaxElements returns the maximum number of elements the cache keeps.
func (c *Cache[T]) MaxElements() int {
	return c.maxElements
}
