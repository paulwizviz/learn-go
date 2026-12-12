package memory

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// joinTagsPoor concatenates strings with += in a loop, allocating on every iteration.
func joinTagsPoor(tags []string) string {
	var out string
	for i, tag := range tags {
		if i > 0 {
			out += ","
		}
		out += tag
	}
	return out
}

// joinTagsBuilder uses strings.Builder with an estimated capacity.
func joinTagsBuilder(tags []string) string {
	var b strings.Builder
	b.Grow(len(tags) * 8)

	for i, tag := range tags {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(tag)
	}
	return b.String()
}

// normaliseTokenString converts []byte -> string -> []byte on every call.
func normaliseTokenString(raw []byte) []byte {
	trimmed := strings.TrimSpace(string(raw))
	lower := strings.ToLower(trimmed)
	return []byte(lower)
}

// normaliseTokenBytes stays in []byte space, avoiding intermediate string conversions.
func normaliseTokenBytes(raw []byte, dst []byte) []byte {
	trimmed := bytes.TrimSpace(raw)
	dst = dst[:0]
	for _, c := range trimmed {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

func Example_joinTags() {
	tags := []string{"go", "memory", "performance"}
	fmt.Println(joinTagsBuilder(tags))

	// Output:
	// go,memory,performance
}

func Example_bytesWithoutStringConversion() {
	raw := []byte("  Go-Memory  ")
	buf := make([]byte, 0, len(raw))
	out := normaliseTokenBytes(raw, buf)
	fmt.Printf("%s\n", out)

	// Output:
	// go-memory
}

var (
	sinkString string
	sinkBytes  []byte
)

func TestJoinTags(t *testing.T) {
	tags := make([]string, 100)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag%03d", i)
	}

	poor := joinTagsPoor(tags)
	opt := joinTagsBuilder(tags)
	if poor != opt {
		t.Fatalf("mismatch between poor and builder output")
	}

	poorAllocs := testing.AllocsPerRun(20, func() {
		sinkString = joinTagsPoor(tags)
	})
	optAllocs := testing.AllocsPerRun(20, func() {
		sinkString = joinTagsBuilder(tags)
	})

	if optAllocs > 2 {
		t.Fatalf("expected strings.Builder with Grow to make at most 2 allocations, got %.0f", optAllocs)
	}
	if poorAllocs <= optAllocs*10 {
		t.Fatalf("expected += loop (%.0f allocs) to allocate far more than Builder (%.0f allocs)", poorAllocs, optAllocs)
	}
}

func TestBytesAvoidsConversion(t *testing.T) {
	raw := []byte("  Content-Type  ")
	buf := make([]byte, 0, 64)

	want := normaliseTokenString(raw)
	got := normaliseTokenBytes(raw, buf)
	if !bytes.Equal(want, got) {
		t.Fatalf("got %q, want %q", got, want)
	}

	strAllocs := testing.AllocsPerRun(20, func() {
		sinkBytes = normaliseTokenString(raw)
	})
	bytesAllocs := testing.AllocsPerRun(20, func() {
		sinkBytes = normaliseTokenBytes(raw, buf)
	})

	if bytesAllocs != 0 {
		t.Fatalf("expected 0 allocations when reusing []byte buffer, got %.0f", bytesAllocs)
	}
	if strAllocs == 0 {
		t.Fatalf("expected string conversion path to allocate, got %.0f", strAllocs)
	}
}

func BenchmarkJoinTags(b *testing.B) {
	tags := make([]string, 100)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag%03d", i)
	}

	b.Run("plus_equals", func(b *testing.B) {
		for range b.N {
			sinkString = joinTagsPoor(tags)
		}
	})

	b.Run("strings_builder", func(b *testing.B) {
		for range b.N {
			sinkString = joinTagsBuilder(tags)
		}
	})
}

func BenchmarkBytesVsStringConversion(b *testing.B) {
	raw := []byte("  Content-Type  ")
	buf := make([]byte, 0, 64)

	b.Run("string_conversions", func(b *testing.B) {
		for range b.N {
			sinkBytes = normaliseTokenString(raw)
		}
	})

	b.Run("bytes_in_place", func(b *testing.B) {
		for range b.N {
			sinkBytes = normaliseTokenBytes(raw, buf)
		}
	})
}
