package memory

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"testing"
)

// boxValue forces a concrete integer > 255 into an escaping interface value.
//
//go:noinline
func boxToAny(v int) any {
	return v
}

// sumGeneric preserves concrete numeric types at compile time without interface boxing.
func sumGeneric[T ~int](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

// appendKeyFmt uses fmt.Appendf (...any), which can box arguments onto the heap.
func appendKeyFmt(dst []byte, prefix string, id int) []byte {
	return fmt.Appendf(dst[:0], "%s:%d", prefix, id)
}

// appendKeyStrconv appends directly without interface boxing using strconv.AppendInt.
func appendKeyStrconv(dst []byte, prefix string, id int) []byte {
	dst = append(dst[:0], prefix...)
	dst = append(dst, ':')
	return strconv.AppendInt(dst, int64(id), 10)
}

func Example_avoidBoxing() {
	fmt.Println("sum:", sumGeneric([]int{10, 20, 30}))

	buf := make([]byte, 0, 32)
	fmt.Printf("key: %s\n", appendKeyStrconv(buf, "user", 42))

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.LogAttrs(context.TODO(), slog.LevelInfo, "request",
		slog.String("route", "/items"),
		slog.Int("status", 200),
	)
	fmt.Print(logBuf.String())

	// Output:
	// sum: 60
	// key: user:42
	// level=INFO msg=request route=/items status=200
}

var (
	sinkInt int
	sinkAny any
)

func TestAvoidBoxing(t *testing.T) {
	nums := []int{1000, 2000, 3000}
	if got := sumGeneric(nums); got != 6000 {
		t.Fatalf("sum mismatch: got %d, want 6000", got)
	}

	genericAllocs := testing.AllocsPerRun(50, func() {
		sinkInt = sumGeneric(nums)
	})
	if genericAllocs != 0 {
		t.Fatalf("expected 0 allocations for generic sum, got %.0f", genericAllocs)
	}

	// Integers outside the runtime's small static cache (0..255) allocate when boxed to an escaping any.
	boxedVal := 98765
	boxedAllocs := testing.AllocsPerRun(50, func() {
		sinkAny = boxToAny(boxedVal)
	})
	if boxedAllocs != 1 {
		t.Fatalf("expected 1 allocation when boxing %d into escaping any, got %.0f", boxedVal, boxedAllocs)
	}

	buf := make([]byte, 0, 64)
	if got, want := string(appendKeyStrconv(buf, "order", 98765)), string(appendKeyFmt(buf, "order", 98765)); got != want {
		t.Fatalf("key mismatch: got %q, want %q", got, want)
	}

	strconvAllocs := testing.AllocsPerRun(50, func() {
		sinkBytes = appendKeyStrconv(buf, "order", boxedVal)
	})
	if strconvAllocs != 0 {
		t.Fatalf("expected 0 allocations for strconv.AppendInt into reused buffer, got %.0f", strconvAllocs)
	}
}

func BenchmarkBoxing(b *testing.B) {
	nums := []int{1000, 2000, 3000}
	buf := make([]byte, 0, 64)
	id := 98765
	prefix := "order"

	b.Run("box_to_any", func(b *testing.B) {
		for range b.N {
			sinkAny = boxToAny(id)
		}
	})

	b.Run("sum_generic", func(b *testing.B) {
		for range b.N {
			sinkInt = sumGeneric(nums)
		}
	})

	b.Run("append_fmt", func(b *testing.B) {
		for range b.N {
			sinkBytes = appendKeyFmt(buf, prefix, id)
		}
	})

	b.Run("append_strconv", func(b *testing.B) {
		for range b.N {
			sinkBytes = appendKeyStrconv(buf, prefix, id)
		}
	})
}
