# Testing

Go includes a built-in `testing` package and the `go test` tool, encouraging tests to be written as plain, readable Go code rather than relying on external domain-specific assertion languages.

## Guidelines

- **Prefer table-driven tests:** Define test scenarios as a slice of anonymous structs (holding a descriptive `name`, inputs, and `want` outputs) and iterate over them using `t.Run`. Adding new edge cases requires only adding a new row to the table without duplicating test logic.
- **Run subtests in parallel where safe:** Call `t.Parallel()` inside `t.Run` blocks for independent, stateless cases to speed up test suites and surface race conditions early when running `go test -race`.
- **Avoid assertion libraries:** Instead of introducing external assertion wrappers, use standard `if` comparisons and report failures with `t.Errorf` or `t.Fatalf` using clear `got` vs `want` messages. For deep comparisons of complex structs, slices, or maps, use `github.com/google/go-cmp/cmp`.
- **Test black-box behaviour with `_test` packages:** Place tests alongside source files (`person_test.go`) and use `package person_test` when testing the exported API as an external caller would, reserving `package person` for testing unexported internals.
- **Avoid BDD-style testing:**
  - **Keep control flow transparent:** Avoid deeply nested `Describe`/`It`/`BeforeEach` hooks in favour of linear setup and `t.Cleanup()`.
  - **Avoid custom mini-languages (DSLs):** Use standard `if` checks rather than fluent matcher APIs (`Expect(...).To(...)`).
  - **Preserve clear failure messages and tooling:** Standard `t.Errorf` calls pinpoint the exact failing line and work natively with `go test -run` and IDE test runners.

**Example: Table-Driven Tests**

`mathutil/mathutil_test.go`

```go
package mathutil_test

import (
 "testing"

 "example.com/project/mathutil"
)

func TestAdd(t *testing.T) {
 t.Parallel()

 tests := []struct {
  name string
  a, b int
  want int
 }{
  {
   name: "distinct positive numbers",
   a:    2,
   b:    3,
   want: 5,
  },
  {
   name: "equal numbers return zero",
   a:    4,
   b:    4,
   want: 0,
  },
  {
   name: "negative and positive numbers",
   a:    -2,
   b:    5,
   want: 3,
  },
 }

 for _, tc := range tests {
  t.Run(tc.name, func(t *testing.T) {
   t.Parallel()

   got := mathutil.Add(tc.a, tc.b)
   if got != tc.want {
    t.Errorf("Add(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
   }
  })
 }
}
```

## Working Examples

- [Unit testing](./unit/doc.md)
- [Benchmarking](./benchmark/doc.md)
- [Fuzz Testing](./fuzz/doc.md)