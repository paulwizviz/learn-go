# Idiomatic Go

Idiomatic Go favours simplicity by avoiding overly complex designs, deep inheritance hierarchies, or heavy use of generics. The code should be easy to read and understand without a lot of mental overhead.

## Naming Conventions

Idiomatic Go uses `MixedCaps` for exported identifiers (public) and `mixedCaps` for unexported ones (private).

### Variable names

A distinctive feature of idiomatic Go is the use of short variable names. This is a deliberate choice guided by a simple but powerful principle: **the length of a variable's name should be proportional to its scope.** This encourages names that are concise but not cryptic, balancing brevity with clarity.

- **Small scope:** For a variable used only within a few lines (like a loop index), a short name like `i`, `k`, or `r` is ideal. The context is immediate, so a longer name would be unnecessary visual noise.
- **Larger scope:** The farther a variable is used from its declaration, the more descriptive its name should be. A variable used throughout a function might be `count` or `customerID`, while a package-level variable would have a fully descriptive name like `MaxActiveConnections`.

### Package names

A Go package is a directory of `.go` files that acts as the compiler's fundamental unit of compilation. Unlike languages where individual files act as the unit of compilation (such as C++, Java, or TypeScript), Go decouples physical file layout from compilation and visibility boundaries. In file-based languages, splitting a domain concept across multiple files forces you to export internal helpers between them, and import paths disappear at the call site—requiring verbose names like `PersonProfile` to preserve context.

In Go, because the entire directory is compiled as one unit, multiple `.go` files can share unexported internals freely while remaining invisible to external callers. Meanwhile, the mandatory `package.Identifier` prefix preserves context at every call site, turning the package name into part of a concise, domain-specific vocabulary (`person.Profile`). Treat a package as a cohesive unit of abstraction rather than a dumping ground for unrelated types and helpers (such as `util`, `common`, or `models`).

Identifier visibility in a package is controlled by capitalisation: identifiers starting with an uppercase letter are exported (visible outside the package), while lowercase identifiers remain unexported (private to the package). Callers access exported identifiers using the package name as a qualifier—for example, `person.Profile` or `person.Move(...)`.

By convention, package names should be short, concise, singular, all-lowercase words without underscores or mixed case (e.g., `strconv` or `http`) describing what the package provides rather than what it contains. If a concept has a long name, abbreviate it only if the abbreviation remains clear and widely recognisable. Avoid generic names that collide with common local variables (such as `buf` or `count`), though you should not worry about package-to-package name collisions—importers can always alias a package locally if needed. Finally, design exported names to avoid "stuttering"—repeating the package name in the identifier. For instance, use `person.Profile` or `person.New()` rather than `person.PersonProfile` or `person.NewPerson()`.

**Example: Modelling an Entity with a Package**

`person/person.go`

```go
package person

// Profile is exported (uppercase) and avoids stuttering (Profile, not PersonProfile).
type Profile struct {
  Name     string
  location string // unexported (lowercase): hidden implementation detail
}

// New is exported and reads cleanly as person.New() when called from outside.
func New(name, startLocation string) *Profile {
 return &Profile{
  Name:     name,
  location: startLocation,
 }
}

// Move updates the unexported location field safely through an exported method.
func (p *Profile) Move(destination string) {
 if isValid(destination) {
  p.location = destination
 }
}

// isValid is unexported: internal helper hidden from callers.
func isValid(destination string) bool {
 return destination != ""
}
```

`main.go`

```go
package main

import (
 "fmt"
 "example.com/project/person"
)

func main() {
 // Callers interact with the cohesive 'person' abstraction via its package qualifier.
 alice := person.New("Alice", "London")
 alice.Move("Edinburgh")

 fmt.Println(alice.Name) // Allowed: Name is exported.
 // fmt.Println(alice.location) // Compile error: location is unexported.
}
```

## Explicit Error Handling

Go does not use exceptions. Instead, it treats errors as ordinary values returned alongside normal results (usually as the final return value). Idiomatic Go code checks these values explicitly using the `if err != nil` pattern, keeping control flow linear, transparent, and predictable.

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

Refer to [error handling working examples](../core/error/doc.md).

## Interfaces

Idiomatic Go favours composition over inheritance and keeps interfaces small—often consisting of just one or two methods. As Rob Pike's Go proverb notes, *"The bigger the interface, the weaker the abstraction."*

- **Implicit satisfaction:** A type does not declare that it implements an interface with an `implements` keyword. If a concrete type defines the required methods, it satisfies the interface automatically—decoupling the definition of a behaviour from its implementation.
- **Accept interfaces, return structs:** Define small interfaces on the *consumer* side (the package calling the behaviour) rather than the *producer* side. Functions should accept interfaces to stay flexible for testing and future implementations, while constructors should return concrete structs so callers have full access to the type's capabilities.
- **Follow `-er` naming conventions:** Single-method interfaces are conventionally named by appending `-er` to the method name—such as `Reader`, `Writer`, `Formatter`, or `Notifier`.
- **Avoid the empty interface (`any` / `interface{}`):** Because `any` expresses no behaviour, using it bypasses compile-time type safety and forces runtime type assertions. Prefer concrete types, small behavioural interfaces, or type parameters (generics) when writing reusable logic.

**Example: Consumer-Defined Interfaces**

```go
package billing

import "fmt"

// Notifier is a small, single-method interface defined by the consumer (billing).
type Notifier interface {
 Notify(recipient, message string) error
}

type Service struct {
 notifier Notifier // Accepts any implementation that satisfies Notifier
}

// NewService accepts an interface (flexible) and returns a concrete struct.
func NewService(n Notifier) *Service {
 return &Service{notifier: n}
}

func (s *Service) Charge(userEmail string, amount float64) error {
 // ... process payment ...
 msg := fmt.Sprintf("Charged £%.2f", amount)
 return s.notifier.Notify(userEmail, msg)
}
```

Refer to [interfaces working example](../customs/doc.md).

## Concurrency

Go treats concurrency as a first-class way to structure programs into independently executing components, rather than merely running tasks in parallel. Instead of guarding shared memory with complex lock hierarchies, idiomatic Go follows a simple principle: *"Do not communicate by sharing memory; instead, share memory by communicating."*

- **Use goroutines for lightweight concurrency:** Launching a function with the `go` keyword creates a goroutine—a cheap, multiplexed execution thread managed by the Go runtime. Always ensure every goroutine has a clear exit condition so it does not leak.
- **Channels orchestrate; mutexes serialise:** Use channels to pass ownership of data, coordinate workflows, and signal completion between goroutines. When you simply need to protect shared state (such as an in-memory map or counter), a `sync.Mutex` is clearer and more idiomatic than a channel.
- **Keep concurrency internal to your API:** Functions should generally execute synchronously and let the *caller* decide whether to run them concurrently with `go`. Only spawn goroutines inside a package when you manage their full lifecycle cleanly.
- **Propagate `context.Context` as the first parameter:** Pass `ctx context.Context` as the first argument to functions performing I/O or concurrent work so callers can cancel operations and enforce timeouts across goroutine boundaries.

**Example: Coordinating Workers with Channels and Context**

```go
package worker

import (
 "context"
 "fmt"
)

// ProcessAll runs jobs concurrently and collects results safely via a channel.
func ProcessAll(ctx context.Context, jobs []string) ([]string, error) {
 results := make(chan string, len(jobs))

 for _, job := range jobs {
  go func(j string) {
   // Pass ownership of the result back via the channel rather than sharing a slice.
   results <- fmt.Sprintf("processed: %s", j)
  }(job)
 }

 var output []string
 for range jobs {
  select {
  case <-ctx.Done():
   return nil, ctx.Err()
  case res := <-results:
   output = append(output, res)
  }
 }

 return output, nil
}
```

Refer to [concurrency working examples](../core/concurrency/doc.md).

## Testing

Go includes a built-in `testing` package and the `go test` tool, encouraging tests to be written as plain, readable Go code rather than relying on external domain-specific assertion languages.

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

## Zero Values

In Go, every variable declared without an explicit initialiser is automatically set to its deterministic **zero value** (`0` for numbers, `false` for booleans, `""` for strings, and `nil` for pointers, slices, maps, channels, and interfaces). A core Go proverb captures how idiomatic types leverage this guarantee: *"Make the zero value useful."*

- **Design structs to work out of the box:** Aim to design structs so their zero value represents a valid, ready-to-use default state without requiring an explicit constructor. In the standard library, `var buf bytes.Buffer` and `var mu sync.Mutex` are immediately usable upon declaration.
- **Use constructors only when invariants require them:** Provide a `New()` function only when a type must validate inputs, initialise internal maps or channels, or enforce non-zero defaults. If a struct simply holds exported fields with sensible zero defaults, let callers instantiate it directly with composite literals (`&Config{Port: 8080}`).
- **Handle `nil` receivers and slices gracefully:** A `nil` slice behaves like an empty slice for `len()`, `cap()`, `range`, and `append()`, so prefer `var items []string` over `items := []string{}` when declaring an empty slice. Methods with pointer receivers can even check `if p == nil` to provide safe default behaviour.

**Example: Making the Zero Value Useful**

```go
package counter

import "sync"

// Tally is ready to use immediately upon declaration (var t counter.Tally).
// Both mu (unlocked sync.Mutex) and counts (nil map) are handled safely.
type Tally struct {
 mu     sync.Mutex
 counts map[string]int
}

func (t *Tally) Increment(key string) {
 t.mu.Lock()
 defer t.mu.Unlock()

 // Lazy initialisation lets callers skip calling a constructor.
 if t.counts == nil {
  t.counts = make(map[string]int)
 }
 t.counts[key]++
}

func (t *Tally) Count(key string) int {
 t.mu.Lock()
 defer t.mu.Unlock()

 // Reading from a nil map safely returns the zero value (0).
 return t.counts[key]
}
```

## References

- [Blog - Idiomatic Go](https://dmitri.shuralyov.com/idiomatic-go)
- [Effective Go](https://go.dev/doc/effective_go) - "Official"
- [Idiomatic Go Naming Conventions (Golang)](https://www.youtube.com/watch?v=yQUAHpEvb9A)
- Mario Carrion
  - [5 Tips for Writing Idiomatic Code in Golang - Part 1](https://www.youtube.com/watch?v=TYQH4Rc6hwQ)
  - [5 Tips for Writing Idiomatic Code in Golang - Part 2](https://www.youtube.com/watch?v=lfQ4qLcE3Bo)
  - [5 Tips for Writing Idiomatic Code in Golang - Part 3](https://www.youtube.com/watch?v=qCg-FIkcJZw)
- [Package naming recommendation](https://go.dev/blog/package-names)
- [Rob Pike's Go Proverbs](http://go-proverbs.github.io/)
- [Using Go modules](https://go.dev/blog/using-go-modules)
