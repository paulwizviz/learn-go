# Error and Panic

This section illustrates techniques for handling errors and panic in Go.

Go does not use exceptions. Instead, it treats errors as ordinary values returned alongside normal results (usually as the final return value). Idiomatic Go code checks these values explicitly using the `if err != nil` pattern, keeping control flow linear, transparent, and predictable.

## Explicit Error Handling

- **Return early ("happy path" alignment):** Check and handle errors immediately rather than wrapping successful logic in `else` blocks. Returning early keeps the main execution path unindented and easy to scan down the left margin.
- **Add context when propagating:** Do not bubble raw errors up the call stack without explanation. Wrap errors with `fmt.Errorf("...: %w", err)` to build a clear trail of what failed while preserving the underlying error for callers to inspect with `errors.Is` or `errors.As`.
- **Name sentinel errors consistently:** Package-level exported error variables should begin with `Err` (such as `ErrEmptyPath`), while local error variables should be named `err` (or `specificError` if multiple errors coexist in the same scope).
- **Reserve `panic` for truly unrecoverable states:** Functions should return `error` values rather than panicking. Use `panic` only when a program cannot safely continue—such as a broken invariant or a critical failure during startup.

**Example: Returning Early and Wrapping Errors**

```go
package storage

import (
 "errors"
 "fmt"
 "os"
)

// ErrEmptyPath is an exported sentinel error (prefixed with Err).
var ErrEmptyPath = errors.New("storage: file path cannot be empty")

func ReadConfig(path string) ([]byte, error) {
 if path == "" {
  return nil, ErrEmptyPath
 }

 data, err := os.ReadFile(path)
 if err != nil {
  // Wrap the error with context (%w) and return early; avoid 'else'.
  return nil, fmt.Errorf("storage: reading config %q: %w", path, err)
 }

 // Happy path remains unindented at the bottom.
 return data, nil
}
```

## Error wrappers

- [working examples](./customs_test.go)
- [standard package errors](./errors_test.go)

## Panic and recover

The pattern to recover from panic is:

```go
defer func() {
 if r := recover(); r != nil {
  fmt.Println("Recovered")
 }
}()
```

[working examples](./recovery_test.go)
