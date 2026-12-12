package memory

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"weak"
)

const headerSize = 16

// extractHeaderLeaky shares the entire payload backing array with the returned sub-slice.
func extractHeaderLeaky(payload []byte) []byte {
	return payload[:headerSize]
}

// extractHeaderClone copies just the header bytes so the large payload can be reclaimed.
func extractHeaderClone(payload []byte) []byte {
	return slices.Clone(payload[:headerSize])
}

// popLeaky removes the last element by reslicing without clearing the trailing pointer.
func popLeaky[T any](s []*T) ([]*T, *T) {
	last := len(s) - 1
	elem := s[last]
	return s[:last], elem
}

// popClean clears the trailing pointer element before reslicing so the GC can reclaim it.
func popClean[T any](s []*T) ([]*T, *T) {
	last := len(s) - 1
	elem := s[last]
	s[last] = nil
	return s[:last], elem
}

// shrinkClean clears all removed trailing elements using the built-in clear function.
func shrinkClean[T any](s []*T, newLen int) []*T {
	clear(s[newLen:])
	return s[:newLen]
}

func Example_subsliceDetachAndPop() {
	payload := make([]byte, 1024)
	copy(payload, "HEADER_123456789")

	header := extractHeaderClone(payload)
	fmt.Printf("header=%q len=%d cap=%d\n", header, len(header), cap(header))

	a, b, c := 10, 20, 30
	items := []*int{&a, &b, &c}
	items, popped := popClean(items)
	fmt.Printf("popped=%d remaining_len=%d\n", *popped, len(items))

	// Output:
	// header="HEADER_123456789" len=16 cap=16
	// popped=30 remaining_len=2
}

// allocatePayloadAndHeader is separated and non-inlined so payload does not stay
// reachable via stack frame temporaries in the caller.
//
//go:noinline
func allocatePayloadAndHeader(clone bool) ([]byte, weak.Pointer[byte]) {
	payload := make([]byte, 1<<20) // 1 MiB backing array
	payload[0] = 'H'
	backingRef := weak.Make(&payload[0])

	if clone {
		return extractHeaderClone(payload), backingRef
	}
	return extractHeaderLeaky(payload), backingRef
}

func TestExtractHeaderDetachesBackingArray(t *testing.T) {
	clonedHeader, clonedBacking := allocatePayloadAndHeader(true)
	if cap(clonedHeader) != headerSize {
		t.Fatalf("expected cloned header capacity %d, got %d", headerSize, cap(clonedHeader))
	}

	runtime.GC()
	if clonedBacking.Value() != nil {
		t.Fatal("expected large backing array to be garbage-collected after cloning header")
	}
	runtime.KeepAlive(clonedHeader)

	leakyHeader, leakyBacking := allocatePayloadAndHeader(false)
	if cap(leakyHeader) != 1<<20 {
		t.Fatalf("expected leaky header capacity %d, got %d", 1<<20, cap(leakyHeader))
	}

	runtime.GC()
	if leakyBacking.Value() == nil {
		t.Fatal("expected leaky sub-slice to keep large backing array alive")
	}
	runtime.KeepAlive(leakyHeader)
}

type largeNode struct {
	data [1024]byte
}

//go:noinline
func makeNodeSliceAndPop(clean bool) ([]*largeNode, weak.Pointer[largeNode]) {
	s := []*largeNode{
		{data: [1024]byte{1}},
		{data: [1024]byte{2}},
		{data: [1024]byte{3}},
	}
	ref := weak.Make(s[2])

	if clean {
		s, _ = popClean(s)
	} else {
		s, _ = popLeaky(s)
	}
	return s, ref
}

func TestPopAndShrinkClearPointers(t *testing.T) {
	cleanSlice, cleanRef := makeNodeSliceAndPop(true)
	runtime.GC()
	if cleanRef.Value() != nil {
		t.Fatal("expected popped element to be reclaimed when trailing slot is cleared")
	}
	runtime.KeepAlive(cleanSlice)

	leakySlice, leakyRef := makeNodeSliceAndPop(false)
	runtime.GC()
	if leakyRef.Value() == nil {
		t.Fatal("expected popped element to remain pinned in unused slice capacity")
	}
	runtime.KeepAlive(leakySlice)

	// Demonstrate clear() when truncating multiple elements at once.
	fresh := []*largeNode{
		{data: [1024]byte{1}},
		{data: [1024]byte{2}},
		{data: [1024]byte{3}},
	}
	shrunk := shrinkClean(fresh, 1)
	if len(shrunk) != 1 {
		t.Fatalf("expected shrunk length 1, got %d", len(shrunk))
	}
	// Elements at indices 1 and 2 in the backing array must now be nil.
	full := shrunk[:cap(shrunk)]
	if full[1] != nil || full[2] != nil {
		t.Fatalf("expected cleared tail slots to be nil, got %v", full[1:])
	}
}
