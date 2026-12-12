package memory

import (
	"fmt"
	"testing"
)

// Point is a small immutable struct suitable for returning by value.
type Point struct {
	X, Y float64
}

// newPoint returns Point by value, allowing it to stay on the caller's stack.
//
//go:noinline
func newPoint(x, y float64) Point {
	return Point{X: x, Y: y}
}

// newPointPtr returns a pointer to a local struct. When not inlined (or when
// retained by the caller), the struct escapes to the heap.
//
//go:noinline
func newPointPtr(x, y float64) *Point {
	return &Point{X: x, Y: y}
}

func Example_valueVsPointerReturn() {
	p1 := newPoint(3, 4)
	p2 := newPointPtr(3, 4)

	fmt.Printf("value: %+v\n", p1)
	fmt.Printf("ptr:   %+v\n", *p2)

	// Output:
	// value: {X:3 Y:4}
	// ptr:   {X:3 Y:4}
}

var (
	sinkPointVal Point
	sinkPointPtr *Point
)

func TestValueVsPointerReturn(t *testing.T) {
	valAllocs := testing.AllocsPerRun(50, func() {
		sinkPointVal = newPoint(1.5, 2.5)
	})
	ptrAllocs := testing.AllocsPerRun(50, func() {
		sinkPointPtr = newPointPtr(1.5, 2.5)
	})

	if valAllocs != 0 {
		t.Fatalf("expected 0 heap allocations when returning Point by value, got %.0f", valAllocs)
	}
	if ptrAllocs != 1 {
		t.Fatalf("expected 1 heap allocation when returning *Point, got %.0f", ptrAllocs)
	}
}

func BenchmarkValueVsPointerReturn(b *testing.B) {
	b.Run("return_value", func(b *testing.B) {
		for range b.N {
			sinkPointVal = newPoint(1.5, 2.5)
		}
	})

	b.Run("return_pointer", func(b *testing.B) {
		for range b.N {
			sinkPointPtr = newPointPtr(1.5, 2.5)
		}
	})
}
