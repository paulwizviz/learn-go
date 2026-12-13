# Go Project Structure

Organising a new project is a foundational task in software development, yet it can be a source of significant friction when adopting Go.

In Go, the language and toolchain define only a few hard boundaries: **repositories** host source code, **modules** (`go.mod`) version collections of **packages**, and special directories such as `internal/` restrict package visibility to the enclosing module. For how Go compiles packages and enforces visibility and naming within them, refer to [Idiomatic Go](./idiomatic.md#naming-packages).

> **Note:** Beyond `go.mod`, package boundaries, and `internal/`, Go prescribes no single fixed directory structure. While the toolchain mechanics below are standard, the repository layouts presented later reflect my own practical recommendations rather than universal Go rules.

## Repositories, Modules and Packages

### Repositories

A repository—typically a Git repository—is where source code lives. In Go, the repository is intrinsic because its location determines the canonical module path used to find, import, and fetch code:

- **Module Path Identity:** Every Go module's name (defined in `go.mod`) is conventionally expected to match the URL where it lives, such as `github.com/username/repository-name`.
- **The `go get` Command:** When you run `go get github.com/username/repository-name`, the Go tooling uses the URL structure to query the version control system directly.
- **Decentralised Fetching:** Unlike ecosystems where a central registry (such as npm or Maven Central) hosts all packages, Go resolves dependencies directly from version control repositories.

### Modules

A module is a collection of related Go packages versioned together as a single unit. It is defined by a `go.mod` file at the root of the module directory, declaring the module's path, the Go version it targets, and its dependencies on other modules. A repository typically contains a single module.

### Packages

A Go package is a directory of `.go` files that acts as the compiler's fundamental unit of compilation and abstraction. Unlike languages where individual files act as the unit of compilation (such as C++, Java, or TypeScript) or rely on separate header files (such as C/C++), Go compiles every `.go` file in a directory together as a single unit.

Refer to [Idomatic Go](./idiomatic.md) for naming conventions.

## Directories by Convention

Go's community and tooling documentation also encourage a few directory conventions that are not compiler-enforced like `internal/`:

- **`cmd/`:** Holds separate `main` packages when a module produces multiple executables—for example, `cmd/web` for a web server and `cmd/worker` for a background worker.
- **Avoid `src/`:** Unlike some other languages, placing code under a `src/` directory is an anti-pattern in Go, as the module root is already the source tree.
- **Avoid unnecessary `pkg/`:** A top-level `pkg/` directory is rarely needed and often turns into a generic dumping ground.

### The `internal/` Boundary

Whereas capitalisation controls visibility at the package boundary, the `internal/` directory enforces encapsulation at the module boundary. Packages placed under `internal/` cannot be imported by code outside the module containing that `internal/` directory—making it the primary mechanism for hiding implementation packages from external consumers.

## Recommended Repository Layouts

There is no fixed way to lay out a Go project beyond the toolchain boundaries above. In practice, I find it helpful to shape a repository around two choices:

- Service-oriented vs library-oriented modules
- Multi-repo vs monorepo organisation

### Service vs Library-Oriented Modules

I categorise Go modules in one of two ways:

- A **service-oriented module** is a runnable application containing one or more `main` packages, each serving as an entry point for an executable. It does not typically expose packages for external modules to import.
- A **library-oriented module** is a collection of reusable packages intended to be imported by other modules, with no `main` packages.

For a **service-oriented module** with a single executable, keeping `main.go` at the root alongside `go.mod` keeps the layout minimal:

```sh
my-project/
  go.mod
  main.go
```

For services with multiple executables, I place thin `main` packages under `cmd/` (for example, `cmd/gateway` and `cmd/datasvc`) and delegate application logic to domain-focused packages under `internal/`:

```sh
my-project/
  go.mod
  cmd/
    gateway/        # Main package for building the gateway executable
      main.go
    datasvc/        # Main package for building the data service executable
      main.go
  internal/         # Module-private packages supporting the cmd executables
    gatewaycli/     # Gateway client implementation
      gateway.go
    datasvc/        # Data service implementation
      datasvc.go
```

For a **library-oriented module**, remember that **Go libraries are distributed as source code rather than pre-compiled binaries**:

- **Distribution:** Adding a Go dependency fetches source code from its version control repository rather than downloading `.jar` or `.dll` binaries from Maven Central or NuGet.
- **Compilation:** The *consumer* compiles library packages from source as part of their own application build.
- **Transparency:** Consumers always have the source code available for inspection and debugging.

A single-package library keeps everything at the module root:

```sh
my-library/
  go.mod
  mylibrary.go
  README.md
```

A multi-package library groups cohesive packages directly under the module root:

```sh
my-library/
  go.mod
  regression/       # Regression package
    regression.go
  neural/           # Neural network package
    neural.go
```

For libraries involving code generation (such as gRPC), separating API definitions from generated Go code and optional hand-written wrappers keeps generated artefacts clean:

```sh
my-grpc-library/
  go.mod
  proto/v1/
    service.proto          # Source-of-truth gRPC service definition
  gen/go/v1/
    service.pb.go          # Generated Go message types (do not edit)
    service_grpc.pb.go     # Generated Go client/server stubs (do not edit)
  client/
    client.go              # Optional hand-written idiomatic wrapper around generated stubs
  README.md
```

### Monorepo vs. Multi-repo

With a **multi-repo** approach, each repository hosts a single self-contained module with `go.mod` at the root.

A multi-repo service module:

```sh
/             # Root of https://github.com/user/project
  .git/
  go.mod
  cmd/
    api/        # Main package for the API executable
  internal/
    handlers/   # HTTP handlers
    person/     # Cohesive domain package
```

A multi-repo library module:

```sh
/             # Root of https://github.com/user/ai
  .git/
  go.mod
  ai.go
```

Here, the repository name (`ai`) matches the root package name, so consumers import and reference it as `ai`.

A **monorepo** hosts multiple independent modules in a single repository—often combining services and shared libraries, each with its own `go.mod` for independent dependency management and versioning:

```sh
/                   # Root of https://github.com/user/project
  .git/
  kycapp/             # KYC service module
    go.mod
    cmd/              # Main packages
      onboardsvc/
      checksvc/
    internal/         # Domain entities
      person/
      company/
  authlib/            # Auth library module
    go.mod
  verifylib/          # Verification library module
    go.mod
```

## Organising Files Within a Package

Once packages are laid out, the next structural choice is how to arrange `.go` files inside each package directory (for file-naming rules and toolchain suffixes, refer to [File Naming](./idiomatic.md#file-naming)).

When a package fits comfortably in a single file, naming it `<package>.go` (such as `person/person.go`) is standard practice. As a package grows, `<package>.go` often serves as an anchor file for the package's primary type, top-level entry points, and shared sentinel errors or constants—a clearer convention than generic buckets such as `common.go` or `utils.go`. That said, `<package>.go` is not mandatory in every multi-file package: if a package divides cleanly into co-equal responsibilities (`encode.go`, `decode.go`, `stream.go`), each file can simply be named after the concern it implements.

Because every `.go` file in a directory shares the same package scope, splitting a large file along functional boundaries carries no import, runtime, or encapsulation cost; its sole purpose is keeping files readable and preventing one monolithic file from becoming unwieldy. Keep each type, its constructors, its methods, and its closely related constants together in the file that owns that responsibility, and aim for a sensible balance—splitting along natural boundaries only once a file grows large enough to warrant it, rather than fragmenting a small package into dozens of tiny files.

## Versioning

Go versions modules using semantic versioning in the form `vX.X.X`.

For a single-module repository (such as `https://github.com/user/ai`), releasing version `v0.0.1` only requires creating a Git tag named `v0.0.1`.

For a monorepo with nested modules (`kycapp/`, `authlib/`, `verifylib/`), the Go toolchain expects each Git tag to be prefixed with the module's relative directory path so modules can evolve independently:

- **`kycapp` v1.0.0:** tag as `kycapp/v1.0.0`
- **`authlib` v1.2.3:** tag as `authlib/v1.2.3`
- **`verifylib` v0.1.0:** tag as `verifylib/v0.1.0`

The `go get` command resolves these path-prefixed tags natively—for example, `go get github.com/user/project/authlib@v1.2.3`.
