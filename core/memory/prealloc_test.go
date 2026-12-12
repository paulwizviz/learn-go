package memory

import (
	"fmt"
	"testing"
)

// transformPoor grows the slice from nil, causing multiple reallocations and copies.
func transformPoor(items []int) []int {
	var result []int
	for _, item := range items {
		result = append(result, item*2)
	}
	return result
}

// transformOptimised pre-allocates the exact capacity needed for append.
func transformOptimised(items []int) []int {
	result := make([]int, 0, len(items))
	for _, item := range items {
		result = append(result, item*2)
	}
	return result
}

// transformIndexed pre-allocates both length and capacity for direct index assignment.
func transformIndexed(items []int) []int {
	result := make([]int, len(items))
	for i, item := range items {
		result[i] = item * 2
	}
	return result
}

// buildIndexPoor creates a map without a capacity hint, triggering bucket growth.
func buildIndexPoor(keys []string) map[string]int {
	m := make(map[string]int)
	for i, k := range keys {
		m[k] = i
	}
	return m
}

// buildIndexOptimised pre-allocates map buckets for the known entry count.
func buildIndexOptimised(keys []string) map[string]int {
	m := make(map[string]int, len(keys))
	for i, k := range keys {
		m[k] = i
	}
	return m
}

func Example_preallocateSlice() {
	items := []int{1, 2, 3, 4, 5}
	optimised := transformOptimised(items)
	indexed := transformIndexed(items)

	fmt.Printf("optimised: len=%d cap=%d vals=%v\n", len(optimised), cap(optimised), optimised)
	fmt.Printf("indexed:   len=%d cap=%d vals=%v\n", len(indexed), cap(indexed), indexed)

	// Output:
	// optimised: len=5 cap=5 vals=[2 4 6 8 10]
	// indexed:   len=5 cap=5 vals=[2 4 6 8 10]
}

var (
	sinkIntSlice []int
	sinkMap      map[string]int
)

func TestPreallocateSlice(t *testing.T) {
	items := make([]int, 1_000)
	for i := range items {
		items[i] = i
	}

	poor := transformPoor(items)
	opt := transformOptimised(items)
	idx := transformIndexed(items)

	for i := range items {
		want := i * 2
		if poor[i] != want || opt[i] != want || idx[i] != want {
			t.Fatalf("mismatch at index %d: poor=%d opt=%d idx=%d want=%d", i, poor[i], opt[i], idx[i], want)
		}
	}

	poorAllocs := testing.AllocsPerRun(20, func() {
		sinkIntSlice = transformPoor(items)
	})
	optAllocs := testing.AllocsPerRun(20, func() {
		sinkIntSlice = transformOptimised(items)
	})
	idxAllocs := testing.AllocsPerRun(20, func() {
		sinkIntSlice = transformIndexed(items)
	})

	if optAllocs != 1 {
		t.Fatalf("expected 1 allocation for pre-allocated append slice, got %.0f", optAllocs)
	}
	if idxAllocs != 1 {
		t.Fatalf("expected 1 allocation for pre-allocated indexed slice, got %.0f", idxAllocs)
	}
	if poorAllocs <= optAllocs {
		t.Fatalf("expected unallocated slice growth (%.0f) to allocate more than pre-allocated (%.0f)", poorAllocs, optAllocs)
	}
}

func TestPreallocateMap(t *testing.T) {
	keys := make([]string, 1_000)
	for i := range keys {
		keys[i] = fmt.Sprintf("key-%04d", i)
	}

	poor := buildIndexPoor(keys)
	opt := buildIndexOptimised(keys)
	if len(poor) != len(keys) || len(opt) != len(keys) {
		t.Fatalf("unexpected map lengths: poor=%d opt=%d want=%d", len(poor), len(opt), len(keys))
	}

	poorAllocs := testing.AllocsPerRun(20, func() {
		sinkMap = buildIndexPoor(keys)
	})
	optAllocs := testing.AllocsPerRun(20, func() {
		sinkMap = buildIndexOptimised(keys)
	})

	if optAllocs >= poorAllocs {
		t.Fatalf("expected pre-allocated map (%.0f allocs) to allocate fewer times than unhinted map (%.0f allocs)", optAllocs, poorAllocs)
	}
}

func BenchmarkPreallocateSlice(b *testing.B) {
	items := make([]int, 1_000)
	for i := range items {
		items[i] = i
	}

	b.Run("poor_append", func(b *testing.B) {
		for range b.N {
			sinkIntSlice = transformPoor(items)
		}
	})

	b.Run("optimised_append", func(b *testing.B) {
		for range b.N {
			sinkIntSlice = transformOptimised(items)
		}
	})

	b.Run("optimised_indexed", func(b *testing.B) {
		for range b.N {
			sinkIntSlice = transformIndexed(items)
		}
	})
}

func BenchmarkPreallocateMap(b *testing.B) {
	keys := make([]string, 1_000)
	for i := range keys {
		keys[i] = fmt.Sprintf("key-%04d", i)
	}

	b.Run("poor_map", func(b *testing.B) {
		for range b.N {
			sinkMap = buildIndexPoor(keys)
		}
	})

	b.Run("optimised_map", func(b *testing.B) {
		for range b.N {
			sinkMap = buildIndexOptimised(keys)
		}
	})
}
