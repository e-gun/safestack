package safestack

import (
	"fmt"
	"sync"
)

// SafeStack is a thread-safe, optionally bounded LIFO stack.
type SafeStack[T any] struct {
	items   []T // unexported to prevent unsynchronized access
	mutex   sync.RWMutex
	Maxsize int
}

// NewSafeStack creates a new SafeStack from the given items (copied).
func NewSafeStack[T any](items []T) *SafeStack[T] {
	if items == nil {
		items = []T{}
	}
	return &SafeStack[T]{
		items:   append([]T(nil), items...), // defensive copy
		mutex:   sync.RWMutex{},
		Maxsize: 0,
	}
}

// NewMax sets the max stack size; trims to that size if necessary,
// dropping the deepest (oldest) items first.
// NewMax(2) on stack [1, 2, 3] -> [2, 3]
func (s *SafeStack[T]) NewMax(n int) {
	if n < 0 {
		panic("safestack: negative max size")
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	// Inline Trim logic under a single lock acquisition (avoids double-lock).
	if n > 0 && n < len(s.items) {
		s.items = append([]T(nil), s.items[len(s.items)-n:]...) // slice + copy to drop low-index capacity
	}
	s.Maxsize = n
}

// Trim drops the stack down to n items, dropping the deepest items first.
// Trim(2) on stack [1, 2, 3] -> [2, 3]
func (s *SafeStack[T]) Trim(n int) {
	if n < 0 {
		panic("safestack: negative trim size")
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if n < len(s.items) {
		s.items = append([]T(nil), s.items[len(s.items)-n:]...) // slice + copy to drop low-index capacity
	}
}

// RePopulate replaces the stack contents with a new slice, trimmed to Maxsize if set.
// Item order matches the input slice (oldest first).
func (s *SafeStack[T]) RePopulate(items []T) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if items == nil {
		s.items = []T{}
		return
	}
	s.items = append([]T(nil), items...) // defensive copy

	if s.Maxsize > 0 && len(s.items) > s.Maxsize {
		s.items = s.items[len(s.items)-s.Maxsize:]
	}
}

// Push adds an item to the top of the stack, dropping the oldest item if Maxsize is exceeded.
// Push(3) onto [1, 2] -> [1, 2, 3]
func (s *SafeStack[T]) Push(item T) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.items = append(s.items, item)
	if s.Maxsize > 0 && len(s.items) > s.Maxsize {
		s.items = append([]T(nil), s.items[1:]...) // copy to release dropped capacity
	}
}

// PushMany adds multiple items to the top of the stack, oldest first.
// Locks once for all items instead of per-item.
// PushMany([1, 2, 3]) onto [-1, 0] -> [-1, 0, 1, 2, 3]
func (s *SafeStack[T]) PushMany(items []T) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Append all items first; trim once at the end.
	s.items = append(s.items, items...)
	if s.Maxsize > 0 && len(s.items) > s.Maxsize {
		s.items = append([]T(nil), s.items[len(s.items)-s.Maxsize:]...) // slice + copy to drop low-index capacity
	}
}

// Len returns the number of items in the stack.
func (s *SafeStack[T]) Len() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return len(s.items)
}

// Peek returns the top item without removing it.
// Peek() on [1, 2, 3] -> 3, nil
func (s *SafeStack[T]) Peek() (T, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if len(s.items) == 0 {
		var zero T
		return zero, fmt.Errorf("empty stack")
	}
	return s.items[len(s.items)-1], nil
}

// Pop removes and returns the top item from the stack.
// Pop() on [1, 2, 3] -> 3, nil; stack becomes [1, 2].
func (s *SafeStack[T]) Pop() (T, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(s.items) == 0 {
		var zero T
		return zero, fmt.Errorf("empty stack")
	}

	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, nil
}

// AssumeSafePop pops the top item, panicking is avoided by returning the
// zero value if the stack is empty. Only use when you are certain the stack
// has items.
func (s *SafeStack[T]) AssumeSafePop() T {
	item, _ := s.Pop()
	return item
}

// Clear empties the stack.
func (s *SafeStack[T]) Clear() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.items = []T{}
}

// PeekAll returns all items in LIFO order without modifying the stack.
// Push(1), Push(2), Push(3) -> [3, 2, 1]
func (s *SafeStack[T]) PeekAll() []T {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	n := len(s.items)
	out := make([]T, n)
	for i := 0; i < n; i++ {
		out[n-1-i] = s.items[i]
	}
	return out
}

// PeekAtSlice returns all items in FIFO order (oldest first) without modifying the stack.
// Push(1), Push(2), Push(3) -> [1, 2, 3]
func (s *SafeStack[T]) PeekAtSlice() []T {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	out := make([]T, len(s.items))
	copy(out, s.items)
	return out
}

// PopAll returns all items in LIFO order and empties the stack.
// Push(1), Push(2), Push(3) -> [3, 2, 1]; stack becomes empty.
func (s *SafeStack[T]) PopAll() []T {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	n := len(s.items)
	out := make([]T, n)
	for i := 0; i < n; i++ {
		out[n-1-i] = s.items[i]
	}
	s.items = []T{}
	return out
}

// PopSlice returns all items in FIFO order (oldest first) and empties the stack.
// Push(1), Push(2), Push(3) -> [1, 2, 3]; stack becomes empty.
func (s *SafeStack[T]) PopSlice() []T {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	out := make([]T, len(s.items))
	copy(out, s.items)
	s.items = []T{}
	return out
}

// Reverse inverts the item order in the stack, in-place.
// [1, 2, 3] -> [3, 2, 1]
func (s *SafeStack[T]) Reverse() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, j := 0, len(s.items)-1; i < j; i, j = i+1, j-1 {
		s.items[i], s.items[j] = s.items[j], s.items[i]
	}
}
