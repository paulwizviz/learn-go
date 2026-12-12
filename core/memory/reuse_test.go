package memory

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"sync"
	"testing"
)

// processRecordsAlloc allocates a fresh scratch buffer on every record before writing.
func processRecordsAlloc(w io.Writer, records [][]byte) error {
	for _, rec := range records {
		buf := make([]byte, 0, len(rec)+4)
		buf = append(buf, "rec:"...)
		buf = append(buf, rec...)
		if _, err := w.Write(buf); err != nil {
			return err
		}
	}
	return nil
}

// processRecordsReuse resets a single scratch buffer in place across loop iterations.
func processRecordsReuse(w io.Writer, records [][]byte) error {
	buf := make([]byte, 0, 64)
	for _, rec := range records {
		buf = buf[:0]
		buf = append(buf, "rec:"...)
		buf = append(buf, rec...)
		if _, err := w.Write(buf); err != nil {
			return err
		}
	}
	return nil
}

const maxPooledBufCap = 64 * 1024

var bufPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// formatPayloadNoPool allocates a fresh bytes.Buffer per call.
func formatPayloadNoPool(data []byte) string {
	var buf bytes.Buffer
	buf.WriteString("payload:")
	buf.Write(data)
	return buf.String()
}

// formatPayload reuses a pooled bytes.Buffer and discards oversized buffers.
func formatPayload(data []byte) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer func() {
		if buf.Cap() <= maxPooledBufCap {
			bufPool.Put(buf)
		}
	}()

	buf.WriteString("payload:")
	buf.Write(data)
	return buf.String()
}

func Example_reuseSliceAndPool() {
	records := [][]byte{[]byte("alpha"), []byte("beta")}
	var out bytes.Buffer
	_ = processRecordsReuse(&out, records)
	fmt.Println("output:", out.String())
	fmt.Println(formatPayload([]byte("ok")))

	// Output:
	// output: rec:alpharec:beta
	// payload:ok
}

var sinkErr error

func TestReuseSliceInLoop(t *testing.T) {
	records := make([][]byte, 100)
	for i := range records {
		records[i] = []byte("item-" + strconv.Itoa(i))
	}

	var allocOut, reuseOut bytes.Buffer
	if err := processRecordsAlloc(&allocOut, records); err != nil {
		t.Fatal(err)
	}
	if err := processRecordsReuse(&reuseOut, records); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(allocOut.Bytes(), reuseOut.Bytes()) {
		t.Fatalf("output mismatch: got %q, want %q", reuseOut.String(), allocOut.String())
	}

	allocAllocs := testing.AllocsPerRun(20, func() {
		sinkErr = processRecordsAlloc(io.Discard, records)
	})
	reuseAllocs := testing.AllocsPerRun(20, func() {
		sinkErr = processRecordsReuse(io.Discard, records)
	})

	if reuseAllocs > 1 {
		t.Fatalf("expected at most 1 allocation when reusing slice in loop, got %.0f", reuseAllocs)
	}
	if allocAllocs < 50 {
		t.Fatalf("expected per-iteration allocation path to allocate heavily, got %.0f", allocAllocs)
	}
}

func TestSyncPoolFormatPayload(t *testing.T) {
	small := bytes.Repeat([]byte("a"), 128)
	if got := formatPayload(small); got != formatPayloadNoPool(small) {
		t.Fatalf("payload mismatch: got %q", got)
	}

	// Verify concurrent safety across workers (validated with -race).
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			msg := fmt.Appendf(nil, "worker-%d", id)
			want := "payload:" + string(msg)
			for range 50 {
				if got := formatPayload(msg); got != want {
					t.Errorf("concurrent mismatch: got %q, want %q", got, want)
				}
			}
		}(g)
	}
	wg.Wait()

	// Verify oversized buffers are not retained in the pool:
	// Drain pool first, process an oversized payload, then inspect next Get().
	oversized := make([]byte, maxPooledBufCap+1024)
	_ = formatPayload(oversized)

	// Any buffer returned by the pool must never exceed maxPooledBufCap.
	for range 10 {
		b := bufPool.Get().(*bytes.Buffer)
		if b.Cap() > maxPooledBufCap {
			t.Fatalf("oversized buffer capacity %d retained in pool (max %d)", b.Cap(), maxPooledBufCap)
		}
		bufPool.Put(b)
	}
}

func BenchmarkReuseSlice(b *testing.B) {
	records := make([][]byte, 100)
	for i := range records {
		records[i] = []byte("item-" + strconv.Itoa(i))
	}

	b.Run("alloc_each_iter", func(b *testing.B) {
		for range b.N {
			sinkErr = processRecordsAlloc(io.Discard, records)
		}
	})

	b.Run("reuse_slice", func(b *testing.B) {
		for range b.N {
			sinkErr = processRecordsReuse(io.Discard, records)
		}
	})
}

func BenchmarkFormatPayloadPool(b *testing.B) {
	payload := bytes.Repeat([]byte("x"), 256)

	b.Run("no_pool", func(b *testing.B) {
		for range b.N {
			sinkString = formatPayloadNoPool(payload)
		}
	})

	b.Run("sync_pool", func(b *testing.B) {
		for range b.N {
			sinkString = formatPayload(payload)
		}
	})
}
