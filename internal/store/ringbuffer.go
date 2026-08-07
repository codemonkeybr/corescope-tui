package store

// RingBuffer holds the last N items, oldest evicted first. Used to cap the
// live packet feed's memory use regardless of how long the app has run.
type RingBuffer[T any] struct {
	items []T
	cap   int
	start int
	size  int
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	return &RingBuffer[T]{items: make([]T, capacity), cap: capacity}
}

func (r *RingBuffer[T]) Push(v T) {
	idx := (r.start + r.size) % r.cap
	r.items[idx] = v
	if r.size < r.cap {
		r.size++
	} else {
		r.start = (r.start + 1) % r.cap
	}
}

// Slice returns items oldest-to-newest.
func (r *RingBuffer[T]) Slice() []T {
	out := make([]T, r.size)
	for i := 0; i < r.size; i++ {
		out[i] = r.items[(r.start+i)%r.cap]
	}
	return out
}

func (r *RingBuffer[T]) Len() int { return r.size }
