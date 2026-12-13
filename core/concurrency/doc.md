# Concurrency

Concurrency is one of Go's most powerful and discussed features. My initial exploration has been to understand the distinction between concurrency and parallelism, a concept Rob Pike explains well (see official [document](https://www.golang-book.com/books/intro/10) and [Rob Pike's talk](https://go.dev/blog/waza-talk)). My notes here document my observations on the core components of Go's concurrency model.

Go treats concurrency as a first-class way to structure programs into independently executing components, rather than merely running tasks in parallel. Instead of guarding shared memory with complex lock hierarchies, idiomatic Go follows a simple principle: *"Do not communicate by sharing memory; instead, share memory by communicating."*

## Guidelines

### Use goroutines for lightweight concurrency

Launching a function with the `go` keyword creates a goroutine—a cheap, multiplexed execution thread managed by the Go runtime. Always ensure every goroutine has a clear exit condition so it does not leak.

### Channels orchestrate; mutexes serialise

Use channels to pass ownership of data, coordinate workflows, and signal completion between goroutines. When you simply need to protect shared state (such as an in-memory map or counter), a `sync.Mutex` is clearer and more idiomatic than a channel.

### Keep concurrency internal to your API

Functions should generally execute synchronously and let the *caller* decide whether to run them concurrently with `go`. Only spawn goroutines inside a package when you manage their full lifecycle cleanly.

### Propagate `context.Context` as the first parameter

Pass `ctx context.Context` as the first argument to functions performing I/O or concurrent work so callers can cancel operations and enforce timeouts across goroutine boundaries.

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

## Working Examples

- [Channels](./channel/doc.md)
- [Goroutines](./goroutine/doc.md)
- [Waitgroup](./waitgroup/doc.md)
- [Concurrency patterns](https://github.com/paulwizviz/advanced-go/blob/main/docs/concurrent.md)

## References

- Matt Kodvb
  - [Go Class: 22 What is Concurrency?](https://www.youtube.com/watch?v=A3R-4ZYBqvE&list=PLoILbKo9rG3skRCj37Kn5Zj803hhiuRK6)
  - [Go Class: 23 CSP, Goroutines, and Channels](https://www.youtube.com/watch?v=zJd7Dvg3XCk&list=PLoILbKo9rG3skRCj37Kn5Zj803hhiuRK6)
  - [Go Class: 24 Select](https://www.youtube.com/watch?v=tG7gII0Ax0Q&list=PLoILbKo9rG3skRCj37Kn5Zj803hhiuRK6)
  - [Go Class: 26 Channels in Detail](https://www.youtube.com/watch?v=fCkxKGd6CVQ&list=PLoILbKo9rG3skRCj37Kn5Zj803hhiuRK6)
