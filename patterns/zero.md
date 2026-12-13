# Zero Values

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