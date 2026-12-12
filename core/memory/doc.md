# Memory Management Examples

This section provides executable tests, examples, and benchmarks demonstrating the memory optimisation guidelines outlined in [Memory Management](../../concepts/memory.md).

## Guidelines Covered

1. **Pre-allocate slices and maps:** [prealloc_test.go](./prealloc_test.go)
2. **Avoid returning pointers unnecessarily:** [escape_test.go](./escape_test.go)
3. **Prevent backing-array memory leaks when sub-slicing:** [subslice_test.go](./subslice_test.go)
4. **Build strings efficiently:** [strings_test.go](./strings_test.go)
5. **Reuse buffers and temporary objects:** [reuse_test.go](./reuse_test.go)
6. **Order struct fields to minimise padding:** [alignment_test.go](./alignment_test.go)
7. **Avoid unnecessary interface boxing:** [boxing_test.go](./boxing_test.go)
8. **Measure before and after optimising:** [measure_test.go](./measure_test.go)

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
