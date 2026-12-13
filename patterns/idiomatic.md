# Idiomatic Go

**Idiomatic Go** refers to writing Go code in the natural style shaped by the language's design, its standard library, and shared community conventions (such as *Effective Go*, the Go team's *Code Review Comments*, and the *Go Proverbs*). Rather than forcing habits imported from other languages—such as deep inheritance hierarchies, heavy generic abstractions, or elaborate design patterns—onto Go, idiomatic code favours simplicity, clarity, and low mental overhead so any Go developer can read and reason about it quickly.

Go enjoys an unusually strong consensus around these core idioms, reinforced by tooling (`gofmt` standardises formatting automatically, and the compiler enforces visibility via capitalisation and rejects unused imports and variables). At the same time, not every choice is rigid orthodoxy: while foundational naming and package conventions are broadly agreed upon, evolving features (such as when to introduce generics) and repository structure leave room for practical judgement.

This guide focuses on Go's widely accepted conventions for **identifiers and variables**, **packages**, and **source files**. For opinionated recommendations on structuring repositories, modules, and files within a package, see [Go Project Structure](./layout.md).

## Identifiers and Variables

In Go, identifier names serve both the reader and the compiler. Rather than encoding type metadata, access modifiers (`public`/`private`), or redundant prefixes into names, idiomatic Go favours clarity without verbosity—relying on local context and the package qualifier to supply meaning while using capitalisation to express visibility. Two complementary principles govern how identifiers and variables are named: consistent casing rules and scaling name length with scope.

### Capitalisation and Naming Style

Go uses `MixedCaps` or `mixedCaps` rather than underscores (`snake_case`) or `SCREAMING_SNAKE_CASE` for multi-word names. Capitalisation is not merely stylistic—it is the language's visibility rule: identifiers beginning with an uppercase letter (`MixedCaps`) are exported outside their package, whereas identifiers beginning with a lowercase letter (`mixedCaps`) remain unexported. Initialisms and acronyms keep consistent casing (for example, `customerID` or `HTTPClient`, rather than `customerId` or `HttpClient`).

### Scope-Proportional Variable Names

A distinctive feature of idiomatic Go is the use of short variable names, guided by a simple principle: **the length of a variable's name should be proportional to its scope.** This keeps code concise without becoming cryptic:

- **Small scope:** For a variable used only across a few lines (such as a loop index or short-lived reader), a single letter like `i`, `k`, or `r` is ideal because the context is immediate and a longer name adds visual noise.
- **Larger scope:** The farther a variable is used from its declaration, the more descriptive its name should be. A variable used throughout a function might be `count` or `customerID`, while an exported package-level value would carry a descriptive name such as `MaxActiveConnections`.

## Naming Packages

In Go, a package—a directory of `.go` files compiled together as a single unit—serves as the primary unit of abstraction and encapsulation. Because callers outside the package always access exported symbols through the `package.Identifier` qualifier (for example, `person.Profile` or `person.New(...)`), a package name is never just a hidden import path: it forms part of the API vocabulary at every call site. Good package naming therefore focuses on clear responsibility and concise, readable qualifiers.

### Cohesion and Naming Conventions

Because the mandatory `package.Identifier` prefix preserves context at every call site, the package name becomes part of a concise, domain-specific vocabulary (`person.Profile`). Treat each package as a cohesive unit of abstraction rather than a dumping ground for unrelated types and helpers (such as `util`, `common`, or `models`).

By convention, package names should be short, concise, singular, all-lowercase words without underscores or mixed case (such as `strconv` or `http`) describing what the package *provides* rather than what it contains. Abbreviate long concepts only when the abbreviation is clear and widely recognised. Avoid generic package names that collide with common local variables (such as `buf` or `count`), though you need not worry about package-to-package collisions because importers can alias a package locally. Finally, design exported names to avoid "stuttering"—repeating the package name in the identifier. Use `person.Profile` and `person.New()` rather than `person.PersonProfile` or `person.NewPerson()`.

### Example: Modelling an Entity with a Package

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

### Compilation and Visibility

- **Shared package scope:** Identifiers declared in any `.go` file within a directory are directly visible to all other files in the same package without imports.
- **Package-boundary visibility:** Visibility is enforced at the package boundary rather than the file level. Callers outside the package access exported identifiers via the package qualifier (such as `person.Profile` or `person.New(...)`), while unexported identifiers remain private across every file in the package.
- **Clean dependency boundaries:** When compiling a package, the compiler only inspects the exported identifiers of imported packages rather than re-parsing their internals.
- **Module-level encapsulation (`internal/`):** Placing a package under an `internal/` directory restricts imports to packages within the same module, preventing external modules from depending on internal implementation details.

## File Naming

Because the Go compiler treats all `.go` files in a directory as a single package, file names carry no import or visibility significance of their own. Instead, idiomatic file naming serves two practical purposes: respecting the suffixes that the `go` toolchain treats as build rules, and keeping a package easy to navigate around clear responsibilities.

### Toolchain-Enforced Suffixes

The `go` toolchain interprets specific file suffixes as build rules rather than mere labels. Files ending in `_test.go` (such as `person_test.go`) are compiled only during `go test` and excluded from normal builds. Similarly, operating-system and architecture suffixes—following the form `_GOOS.go`, `_GOARCH.go`, or `_GOOS_GOARCH.go`, such as `file_linux.go`, `file_darwin.go`, or `crc32_arm64.go`—act as implicit build constraints. When a platform-specific file also contains tests, `_test.go` must always appear last (for example, `exec_linux_test.go`).

### Conventional Special Files

Beyond toolchain-enforced suffixes, Go uses conventional file names for entry points and documentation. An executable `package main` typically places its entry point in `main.go`. For packages that span multiple files or carry substantial documentation, `doc.go` is the idiomatic home for the package-level `// Package ...` overview (and optionally package-wide `//go:generate` directives), integrating cleanly with `go doc` and `pkg.go.dev` without cluttering implementation files; for tiny single-file packages with only a one- or two-line comment, placing the comment directly at the top of `<package>.go` avoids unnecessary boilerplate.

Libraries and code generators also follow two further conventions: `export_test.go` (declared in `package foo`) exposes unexported helpers solely to black-box `package foo_test` tests, and generated files commonly use suffixes such as `*_gen.go` or `*.pb.go` alongside a `// Code generated ... DO NOT EDIT.` header.

### General Source File Names

For general source files, favour short, lowercase names such as `server.go`, `client.go`, or `decode.go`, avoiding `CamelCase` (`UserService.go`) and hyphens (`user-service.go`). Underscores should be used sparingly for multi-word names (`rate_limiter.go`), taking care not to end a file name with an OS or architecture token unless a build constraint is intended. Name files after the responsibility they implement (`encode.go`, `decode.go`) rather than repeating the package name (`json_encode.go`) or grouping by language construct (`types.go`, `interfaces.go`, `constants.go`, `utils.go`).

For guidance on splitting files within a package and structuring directories across services, libraries, and monorepos, see [Organising Files Within a Package](./layout.md#organising-files-within-a-package).

## References

- [Blog - Idiomatic Go](https://dmitri.shuralyov.com/idiomatic-go)
- [Effective Go](https://go.dev/doc/effective_go)
- [Idiomatic Go Naming Conventions (Golang)](https://www.youtube.com/watch?v=yQUAHpEvb9A)
- Mario Carrion
  - [5 Tips for Writing Idiomatic Code in Golang - Part 1](https://www.youtube.com/watch?v=TYQH4Rc6hwQ)
  - [5 Tips for Writing Idiomatic Code in Golang - Part 2](https://www.youtube.com/watch?v=lfQ4qLcE3Bo)
  - [5 Tips for Writing Idiomatic Code in Golang - Part 3](https://www.youtube.com/watch?v=qCg-FIkcJZw)
- [Package naming recommendation](https://go.dev/blog/package-names)
- [Rob Pike's Go Proverbs](http://go-proverbs.github.io/)
- [Using Go modules](https://go.dev/blog/using-go-modules)
