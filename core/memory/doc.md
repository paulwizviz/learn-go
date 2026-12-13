# Memory Management

This section discusses how Go manages memory, outlines practical coding guidelines to optimise memory usage and reduce garbage collection overhead, and provides executable examples, tests, and benchmarks.

## How Go Manages Memory

Go is a garbage-collected language that balances developer ergonomics with predictable, low-latency memory performance. Rather than requiring manual `malloc`/`free` calls, the Go compiler and runtime collaborate to decide where data lives and when it is reclaimed.

### Stack vs Heap Allocation

Go programs use two primary regions of memory for runtime data:

- **The Stack:** Each goroutine is created with its own contiguous, dynamically sized stack (starting small—typically 2 KB—and growing or shrinking automatically as needed). Local variables whose lifetimes are confined to a single function call are placed here. Stack allocation is fast because it simply moves the stack pointer, and memory is reclaimed automatically when the function returns without involving the garbage collector.
- **The Heap:** Memory that outlives the function that created it, or whose size cannot be safely bounded at compile time, is allocated on the shared heap. Heap allocations are more expensive than stack allocations because they require coordination with the runtime allocator and must eventually be scanned and reclaimed by the garbage collector.

### Escape Analysis

At compile time, the Go compiler performs **escape analysis** to determine whether a variable can safely remain on the stack or must "escape" to the heap. Common reasons a variable escapes include:

- Returning a pointer to a local variable from a function.
- Storing a pointer to a local variable in a slice, map, or struct that outlives the function.
- Passing a value into an interface (`any`) where the compiler cannot statically prove it does not escape.
- Capturing a variable by reference in a closure that outlives the enclosing scope.
- Creating slices or buffers whose size is determined dynamically at runtime or exceeds stack thresholds.

You can inspect the compiler's escape decisions using:

```sh
go build -gcflags="-m" ./...
```

### The Allocator and Garbage Collector

To keep heap allocations fast under concurrency, Go's runtime allocator groups objects into size classes and maintains per-processor (`P`) local caches (`mcache`) so goroutines can allocate small objects with minimal lock contention.

Unused heap memory is reclaimed by Go's **concurrent, tri-colour mark-and-sweep garbage collector (GC)**:

- **Concurrent execution:** Most of the marking and sweeping work runs concurrently alongside your application goroutines, keeping stop-the-world (STW) pauses brief.
- **Pointer scanning cost:** During the mark phase, the GC traverses pointers to identify reachable objects. Types that contain no pointers (such as slices of integers or structs holding only primitive numbers) do not need to be scanned internally by the GC, significantly reducing CPU overhead.
- **Allocation rate drives GC frequency:** The GC runs more frequently when your code allocates heavily on the heap. Reducing allocation count and volume directly lowers both CPU usage and tail latency.

## Guidelines for Optimising Memory

Optimising memory in Go is primarily about **allocating less on the heap**, **reducing pointer density**, and **avoiding unnecessary copying**. Always profile first so you focus effort on hot paths rather than micro-optimising cold code.

### 1. Pre-allocate Slices and Maps When Capacity Is Known

Appending to a slice or inserting into a map without sufficient capacity forces the runtime to allocate a larger backing array or hash table and copy existing elements over—often multiple times as the collection grows.

- **Slices:** Use `make([]T, 0, n)` when appending up to `n` items, or `make([]T, n)` when assigning directly by index.
- **Maps:** Use `make(map[K]V, n)` when you know the approximate number of entries in advance.

**Example: Pre-allocating a Slice**

```go
// Poor: triggers multiple reallocations and copies as the slice grows.
func transformPoor(items []int) []int {
 var result []int
 for _, item := range items {
  result = append(result, item*2)
 }
 return result
}

// Optimised: single allocation with exact capacity.
func transformOptimised(items []int) []int {
 result := make([]int, 0, len(items))
 for _, item := range items {
  result = append(result, item*2)
 }
 return result
}
```

Refer to the [working examples](./prealloc_test.go).

### 2. Avoid Returning Pointers Unnecessarily

A common habit carried over from languages like C++ or Java is passing and returning structs by pointer by default. In Go, returning a pointer to a local struct frequently causes it to escape to the heap, whereas returning a small struct by value lets it stay on the caller's stack.

- **Prefer values for small, immutable structs:** Copying a few machine words on the stack is cheaper than a heap allocation plus GC tracking.
- **Use pointers intentionally:** Reach for pointers when a method must mutate the receiver, when a struct is large enough that copying outweighs heap overhead, or when `nil` carries semantic meaning.

**Example: Value vs Pointer Return**

```go
type Point struct {
 X, Y float64
}

// Likely stays on the stack (no heap allocation or GC scanning).
func NewPoint(x, y float64) Point {
 return Point{X: x, Y: y}
}

// Forces Point to escape to the heap if the caller retains or passes it around.
func NewPointPtr(x, y float64) *Point {
 return &Point{X: x, Y: y}
}
```

Refer to the [working examples](./escape_test.go).

### 3. Prevent Backing-Array Memory Leaks When Sub-slicing

Slicing an existing slice or string (`small := large[:10]`) does not copy the underlying data; `small` shares the same backing array as `large`. Until `small` is garbage collected, the entire `large` backing array remains pinned in memory. Similarly, removing pointer elements from a slice by reslicing leaves stale references in the unused tail.

- **Copy small sub-slices out of large buffers:** Use `slices.Clone` (or `copy` into a newly allocated slice) when retaining a small portion of a much larger buffer.
- **Clear pointer elements when shrinking slices:** Set removed elements holding pointers, interfaces, or strings to `nil` (or their zero value via `clear`) before reslicing so the GC can reclaim the referenced objects.

**Example: Detaching a Sub-slice and Clearing Removed Elements**

```go
import "slices"

// Detach a small header from a multi-megabyte payload so the payload can be freed.
func extractHeader(payload []byte) []byte {
 return slices.Clone(payload[:16])
}

// Clear trailing pointer references when popping from a slice.
func pop[T any](s []*T) ([]*T, *T) {
 last := len(s) - 1
 elem := s[last]
 s[last] = nil // Avoid retaining a hidden pointer in the unused capacity.
 return s[:last], elem
}
```

Refer to the [working examples](./subslice_test.go).

### 4. Build Strings Efficiently

Strings in Go are immutable. Concatenating strings with `+` or `+=` inside a loop allocates a new string and copies all accumulated bytes on every iteration, resulting in $O(n^2)$ memory allocations.

- **Use `strings.Builder`:** It writes into an internal byte slice and converts to a `string` without an extra copy at the end. Call `Grow(n)` if you can estimate the final length.
- **Avoid redundant `string` / `[]byte` conversions:** Converting between `string` and `[]byte` normally allocates and copies data. Keep hot-path data in `[]byte` (using the `bytes` package) until a `string` is strictly required.

**Example: Concatenating Strings with `strings.Builder`**

```go
import "strings"

func joinTags(tags []string) string {
 var b strings.Builder
 // Pre-size if an approximate length is known.
 b.Grow(len(tags) * 8)

 for i, tag := range tags {
  if i > 0 {
   b.WriteByte(',')
  }
  b.WriteString(tag)
 }
 return b.String()
}
```

Refer to the [working examples](./strings_test.go).

### 5. Reuse Buffers and Temporary Objects

In high-throughput code (such as request handlers, parsers, or worker loops), allocating fresh buffers on every iteration creates significant GC pressure.

- **Reset slices in place (`buf = buf[:0]`):** Within a single goroutine or loop, reslicing to length zero clears the logical length while preserving the allocated capacity for the next iteration.
- **Use `sync.Pool` across goroutines:** For expensive, short-lived objects (such as `bytes.Buffer` or scratch slices) shared across concurrent workers, `sync.Pool` lets goroutines borrow and return objects without hitting the heap allocator every time.
  - Always reset an object's state before returning it to the pool (`buf.Reset()`).
  - Avoid putting excessively large buffers back into a pool (cap the maximum capacity you keep) so one unusually large request does not pin oversized memory indefinitely.
  - Remember that the GC can clear `sync.Pool` entries at any cycle; never rely on it for persistent state.

**Example: Reusing a Buffer with `sync.Pool`**

```go
import (
 "bytes"
 "sync"
)

var bufPool = sync.Pool{
 New: func() any {
  return new(bytes.Buffer)
 },
}

func formatPayload(data []byte) string {
 buf := bufPool.Get().(*bytes.Buffer)
 buf.Reset()
 defer func() {
  // Guard against retaining an abnormally large buffer in the pool.
  if buf.Cap() <= 64*1024 {
   bufPool.Put(buf)
  }
 }()

 buf.WriteString("payload:")
 buf.Write(data)
 return buf.String()
}
```

Refer to the [working examples](./reuse_test.go).

### 6. Order Struct Fields to Minimise Padding

To read memory efficiently, CPUs align fields to memory addresses that are multiples of their alignment requirement (typically 8 bytes for `int64`, `float64`, pointers, slices, and strings on 64-bit architectures). The compiler inserts unused **padding bytes** between fields when a smaller field precedes a larger one.

- **Group fields from largest alignment to smallest:** Ordering 8-byte fields first, followed by 4-byte, 2-byte, and 1-byte fields (`bool`, `byte`) eliminates unnecessary internal padding.
- **Apply where volume matters:** This matters most for structs stored in large slices, maps, or caches; do not sacrifice readability on singleton configuration structs for a few bytes.

**Example: Reducing Struct Size Through Field Ordering**

```go
// 24 bytes on 64-bit systems due to padding around 'Active' and 'Flag'.
type RecordUnaligned struct {
 Active bool  // 1 byte + 7 bytes padding
 ID     int64 // 8 bytes
 Flag   byte  // 1 byte + 7 bytes padding
}

// 16 bytes on 64-bit systems: 33% smaller with identical fields.
type RecordAligned struct {
 ID     int64 // 8 bytes
 Active bool  // 1 byte
 Flag   byte  // 1 byte + 6 bytes padding
}
```

Refer to the [working examples](./alignment_test.go).

### 7. Avoid Unnecessary Interface Boxing

Assigning a concrete value to an interface type (such as `any`) packages both a type descriptor and a pointer to the value. Unless the compiler can inline the call and eliminate the allocation, boxing a value into `any` often forces it onto the heap.

- **Prefer concrete types or generics on hot paths:** Generic type parameters (`[T any]`) preserve concrete types at compile time without boxing allocations.
- **Watch out for variadic `...any` helpers:** Functions like `fmt.Sprintf` or legacy logging APIs that accept `...any` frequently cause arguments to escape to the heap. Use typed helpers (such as `strconv` or structured loggers like `log/slog` with typed `slog.Int`/`slog.String` attributes) in performance-critical code.

Refer to the [working examples](./boxing_test.go).

### 8. Measure Before and After Optimising

Never guess where memory is being spent—Go includes built-in tooling to verify whether an optimisation actually reduces allocations:

- **Benchmark allocations:** Run `go test -bench=. -benchmem` to track `B/op` (bytes allocated per operation) and `allocs/op` (number of heap allocations per operation).
- **Inspect escape analysis:** Run `go build -gcflags="-m"` (or `-m=2` for detailed reasons) to verify whether variables stay on the stack.
- **Profile heap usage:** Use `runtime/pprof` or `net/http/pprof` (`go tool pprof`) to inspect `alloc_space`, `alloc_objects`, and `inuse_space` under realistic workloads.

Refer to the [working examples](./measure_test.go).

## Running the Examples

Run all unit tests and `Example` functions:

```sh
go test -v ./core/memory/...
```

Run allocation benchmarks:

```sh
go test -bench=. -benchmem ./core/memory/...
```

Inspect compiler escape analysis decisions:

```sh
go test -c -gcflags="-m" ./core/memory/... -o /dev/null
```

## References

- [Understanding Allocations: the Stack and the Heap - GopherCon SG 2019](https://www.youtube.com/watch?v=ZMZpH4yT7M0)
- [Go Allocations - Memory Layout](https://vladvalkov.dev/go-allocations-memory-layout)
- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide)
- [Diagnostics & Profiling - Official Go Documentation](https://go.dev/doc/diagnostics)
