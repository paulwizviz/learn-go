package memory

import (
	"bytes"
	"fmt"
	"runtime"
	"runtime/pprof"
	"testing"
)

func TestMeasureBeforeAndAfter(t *testing.T) {
	items := make([]int, 500)
	for i := range items {
		items[i] = i
	}

	// 1. Measure allocations directly with testing.AllocsPerRun.
	beforeAllocs := testing.AllocsPerRun(20, func() {
		sinkIntSlice = transformPoor(items)
	})
	afterAllocs := testing.AllocsPerRun(20, func() {
		sinkIntSlice = transformOptimised(items)
	})
	if afterAllocs >= beforeAllocs {
		t.Fatalf("expected optimisation to reduce allocations: before=%.0f after=%.0f", beforeAllocs, afterAllocs)
	}

	// 2. Measure bytes/op and allocs/op programmatically with testing.Benchmark.
	beforeBench := testing.Benchmark(func(b *testing.B) {
		for range b.N {
			sinkIntSlice = transformPoor(items)
		}
	})
	afterBench := testing.Benchmark(func(b *testing.B) {
		for range b.N {
			sinkIntSlice = transformOptimised(items)
		}
	})

	if afterBench.AllocsPerOp() >= beforeBench.AllocsPerOp() {
		t.Fatalf("expected fewer allocs/op: before=%d after=%d",
			beforeBench.AllocsPerOp(), afterBench.AllocsPerOp())
	}
	if afterBench.AllocedBytesPerOp() >= beforeBench.AllocedBytesPerOp() {
		t.Fatalf("expected fewer B/op: before=%d after=%d",
			beforeBench.AllocedBytesPerOp(), afterBench.AllocedBytesPerOp())
	}

	// 3. Capture a heap profile using runtime/pprof.
	runtime.GC()
	var profile bytes.Buffer
	if err := pprof.WriteHeapProfile(&profile); err != nil {
		t.Fatalf("failed to write heap profile: %v", err)
	}
	if profile.Len() == 0 {
		t.Fatal("expected non-empty heap profile")
	}

	// 4. Inspect live runtime memory statistics.
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	if memStats.TotalAlloc == 0 {
		t.Fatal("expected non-zero TotalAlloc in MemStats")
	}
}

func Example_measureWithBenchmark() {
	items := make([]int, 200)
	res := testing.Benchmark(func(b *testing.B) {
		for range b.N {
			sinkIntSlice = transformOptimised(items)
		}
	})
	fmt.Printf("allocs/op=%d\n", res.AllocsPerOp())

	// Output:
	// allocs/op=1
}
