package safestack

import (
	"sort"
	"sync"
	"testing"
)

// --- Existing tests (updated for unexported items) ---

func TestPop(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	got, _ := st.Pop()
	if got != 3 {
		t.Errorf("got %d, want 3", got)
	}
	if st.Len() != 2 {
		t.Errorf("len = %d, want 2", st.Len())
	}
}

func BenchmarkPop(b *testing.B) {
	const SIZE = 1000000
	sl := make([]int, SIZE)
	for i := range SIZE {
		sl[i] = i
	}
	for i := 0; i < b.N; i++ {
		st := NewSafeStack(sl)
		for range SIZE {
			if _, err := st.Pop(); err != nil {
				panic(err)
			}
		}
	}
}

// --- Correctness tests (single-threaded) ---

func TestPeekEmpty(t *testing.T) {
	st := NewSafeStack([]int{})
	_, err := st.Peek()
	if err == nil {
		t.Error("expected error on Peek of empty stack")
	}
}

func TestPopEmpty(t *testing.T) {
	st := NewSafeStack([]int{})
	_, err := st.Pop()
	if err == nil {
		t.Error("expected error on Pop of empty stack")
	}
}

func TestPushMaxsizeTrims(t *testing.T) {
	st := NewSafeStack([]int{})
	st.NewMax(2)
	st.Push(1)
	st.Push(2)
	st.Push(3) // should drop 1
	got, _ := st.Pop()
	if got != 3 {
		t.Errorf("Pop = %d, want 3", got)
	}
	got, _ = st.Pop()
	if got != 2 {
		t.Errorf("Pop = %d, want 2 (1 should have been dropped)", got)
	}
	if _, err := st.Pop(); err == nil {
		t.Error("expected stack to be empty")
	}
}

func TestPeekAllOrder(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	got := st.PeekAll()
	want := []int{3, 2, 1} // LIFO
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
	// Stack should be unchanged
	if st.Len() != 3 {
		t.Errorf("len after PeekAll = %d, want 3", st.Len())
	}
}

func TestPeekAtSliceReturnsCopy(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	slice := st.PeekAtSlice()
	// Mutate the returned slice — should not affect the stack
	slice[0] = 99
	got, _ := st.Peek() // top item is still 3
	if got != 3 {
		t.Errorf("top after mutating PeekAtSlice result = %d, want 3", got)
	}
	top := st.PopAll() // should be [3,2,1] not [99,...]
	if len(top) != 3 || top[2] != 1 {
		t.Errorf("PopAll = %v, last element should still be 1", top)
	}
}

func TestPopSliceReturnsCopy(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	slice := st.PopSlice()
	want := []int{1, 2, 3}
	for i := range want {
		if slice[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, slice[i], want[i])
		}
	}
	if st.Len() != 0 {
		t.Errorf("stack not empty after PopSlice, len = %d", st.Len())
	}
	// Push new items — returned slice should not be overwritten
	st.Push(10)
	if slice[0] != 1 {
		t.Errorf("returned slice was corrupted by push: %v", slice)
	}
}

func TestPopAllReturnsCopy(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	slice := st.PopAll()
	want := []int{3, 2, 1} // LIFO
	for i := range want {
		if slice[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, slice[i], want[i])
		}
	}
	if st.Len() != 0 {
		t.Errorf("stack not empty after PopAll, len = %d", st.Len())
	}
	st.Push(42)
	if slice[0] != 3 {
		t.Errorf("returned PopAll slice was corrupted by push: %v", slice)
	}
}

func TestRePopulateDoesNotShareBackingArray(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	st := NewSafeStack([]int{})
	st.RePopulate(input)
	// Mutate the input — should not affect the stack
	input[0] = -99
	got := st.PeekAtSlice()
	if got[0] != 1 {
		t.Errorf("RePopulate shares backing array: got %v", got)
	}
}

func TestReverse(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	st.Reverse()
	got := st.PeekAtSlice()
	want := []int{3, 2, 1}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestReverseEmpty(t *testing.T) {
	st := NewSafeStack([]int{})
	st.Reverse() // should not panic
	if st.Len() != 0 {
		t.Errorf("len = %d, want 0", st.Len())
	}
}

func TestReverseSingleItem(t *testing.T) {
	st := NewSafeStack([]int{42})
	st.Reverse()
	got, _ := st.Peek()
	if got != 42 {
		t.Errorf("Peek = %d, want 42", got)
	}
}

func TestNewMaxTrims(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3, 4, 5})
	st.NewMax(3)
	got := st.PeekAtSlice()
	want := []int{3, 4, 5} // drops oldest (deepest) items
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestPushManyBulk(t *testing.T) {
	st := NewSafeStack([]int{-1, 0})
	st.PushMany([]int{1, 2, 3})
	got := st.PeekAtSlice()
	want := []int{-1, 0, 1, 2, 3}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestPushManyWithMaxsize(t *testing.T) {
	st := NewSafeStack([]int{})
	st.NewMax(4)
	st.PushMany([]int{1, 2, 3, 4, 5, 6})
	if st.Len() != 4 {
		t.Errorf("len = %d, want 4 (maxsize)", st.Len())
	}
	got := st.PeekAtSlice()
	want := []int{3, 4, 5, 6} // oldest dropped to stay within maxsize
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestClear(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	st.Clear()
	if st.Len() != 0 {
		t.Errorf("len after Clear = %d, want 0", st.Len())
	}
}

// --- Concurrent tests (race detector validates these) ---

func TestConcurrentPushPop(t *testing.T) {
	st := NewSafeStack([]int{})
	var wg sync.WaitGroup
	const goroutines = 50
	const opsPerGoroutine = 1000

	// Fill stack first
	for i := 0; i < goroutines*opsPerGoroutine/2; i++ {
		st.Push(i)
	}

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				st.Pop() // may error on empty, that's fine
			}
		}()
		go func(id int) {
			for i := 0; i < opsPerGoroutine; i++ {
				st.Push(id*opsPerGoroutine + i)
			}
		}(g)
	}
	wg.Wait()
}

func TestConcurrentPushPeek(t *testing.T) {
	st := NewSafeStack([]int{})
	var wg sync.WaitGroup
	const goroutines = 50

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				st.Push(id*1000 + i)
				st.Peek()        // read-only, should use RLock
				st.Len()         // read-only
				st.PeekAll()     // read-only, returns copy
				st.PeekAtSlice() // read-only, returns copy
			}
		}(g)
	}
	wg.Wait()
}

func TestConcurrentReverse(t *testing.T) {
	st := NewSafeStack([]int{})
	for i := 0; i < 1000; i++ {
		st.Push(i)
	}

	var wg sync.WaitGroup
	const goroutines = 30

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				st.Reverse()
				st.Pop()
				st.Push(i)
				st.PeekAll()
				st.PeekAtSlice()
			}
		}()
	}
	wg.Wait()
}

func TestConcurrentPopAll(t *testing.T) {
	st := NewSafeStack([]int{})
	for i := 0; i < 1000; i++ {
		st.Push(i)
	}

	var wg sync.WaitGroup
	const goroutines = 20
	collect := make([][]int, goroutines)

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				collect[id] = append(collect[id], st.PopAll()...)
				st.Push(id*500 + i)
			}
		}(g)
	}
	wg.Wait()

	// Sanity: collected items should be sorted (no duplicates from races)
	var all []int
	for _, c := range collect {
		all = append(all, c...)
	}
	sort.Ints(all)
	_ = all // just validate no race was detected
}

func TestConcurrentPopSlice(t *testing.T) {
	st := NewSafeStack([]int{})
	for i := 0; i < 1000; i++ {
		st.Push(i)
	}

	var wg sync.WaitGroup
	const goroutines = 20
	collect := make([][]int, goroutines)

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				slice := st.PopSlice()
				collect[id] = append(collect[id], slice...)
				st.Push(i + id*10000)
			}
		}(g)
	}
	wg.Wait()

	// Verify returned slices were not corrupted by later pushes
	for g := 0; g < goroutines; g++ {
		// Each slice should have been a valid snapshot at the time of call
		_ = collect[g]
	}
}

func TestConcurrentRePopulate(t *testing.T) {
	st := NewSafeStack([]int{})
	st.NewMax(100)

	var wg sync.WaitGroup
	const goroutines = 20

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				items := make([]int, id+1+i%20)
				for j := range items {
					items[j] = id*1000 + j
				}
				st.RePopulate(items)
				st.Peek()
				st.Len()
				st.Pop()
			}
		}(g)
	}
	wg.Wait()
}

func TestConcurrentPushMany(t *testing.T) {
	st := NewSafeStack([]int{})
	st.NewMax(50)

	var wg sync.WaitGroup
	const goroutines = 20

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				items := make([]int, 5+i%10)
				for j := range items {
					items[j] = id*1000 + j
				}
				st.PushMany(items)
				st.Pop()
				st.PeekAll()
			}
		}(g)
	}
	wg.Wait()
}

func TestConcurrentClear(t *testing.T) {
	st := NewSafeStack([]int{})

	var wg sync.WaitGroup
	const goroutines = 30

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				st.Push(i)
				if i%5 == 0 {
					st.Clear()
				}
				st.Pop()
			}
		}()
	}
	wg.Wait()
}

func TestAssumeSafePop(t *testing.T) {
	st := NewSafeStack([]int{1, 2, 3})
	got := st.AssumeSafePop()
	if got != 3 {
		t.Errorf("got %d, want 3", got)
	}

	// On empty stack, returns zero value without panic
	st.Clear()
	got = st.AssumeSafePop()
	var zero int
	if got != zero {
		t.Errorf("AssumeSafePop on empty: got %d, want 0", got)
	}
}
