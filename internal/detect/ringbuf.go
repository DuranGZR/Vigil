package detect

import "sync"

// RingBuffer stores up to a fixed capacity of the most recent items in FIFO order.
type RingBuffer[T any] struct {
	mu    sync.RWMutex
	buf   []T
	cap   int
	start int
	count int
}

// NewRingBuffer creates a fixed-capacity ring buffer.
// If capacity is less than 1, it defaults to 1.
func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity < 1 {
		capacity = 1
	}
	return &RingBuffer[T]{
		buf: make([]T, capacity),
		cap: capacity,
	}
}

// Push appends v to the buffer, overwriting the oldest item when full.
func (r *RingBuffer[T]) Push(v T) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.count < r.cap {
		idx := (r.start + r.count) % r.cap
		r.buf[idx] = v
		r.count++
		return
	}
	r.buf[r.start] = v
	r.start = (r.start + 1) % r.cap
}

// Snapshot returns a copy of the items in oldest-to-newest order.
func (r *RingBuffer[T]) Snapshot() []T {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.count == 0 {
		return nil
	}
	out := make([]T, r.count)
	for i := 0; i < r.count; i++ {
		out[i] = r.buf[(r.start+i)%r.cap]
	}
	return out
}

// Last returns up to the most recent n items in oldest-to-newest order.
func (r *RingBuffer[T]) Last(n int) []T {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.count == 0 || n <= 0 {
		return nil
	}
	if n > r.count {
		n = r.count
	}
	offset := r.count - n
	out := make([]T, n)
	for i := 0; i < n; i++ {
		out[i] = r.buf[(r.start+offset+i)%r.cap]
	}
	return out
}

// Len returns the current number of stored items.
func (r *RingBuffer[T]) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.count
}
