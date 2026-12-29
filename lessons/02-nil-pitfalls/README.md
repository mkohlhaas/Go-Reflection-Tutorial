# Lesson 2: Nil Interface Pitfalls

**Run:** `make run-02-nil-pitfalls`

## What you'll learn

The three classic nil-related panics when using Go's `reflect` package:

1. **`.Kind()` on a nil `reflect.Type` panics** — `reflect.TypeOf(nil any)` returns `nil`, and calling `.Kind()` on it crashes
2. **Typed nil vs untyped nil** — `var x any = (*int)(nil)` is **not** `nil`; `x == nil` returns `false`
3. **`.IsNil()` on non-nillable kinds panics** — calling `.IsNil()` on an `int`, `string`, or `struct` kind crashes

Plus a safe `isNil` helper that combines all three checks into one panic-free function.

## Quintessence

Two rules:

1. **`reflect.TypeOf(x)` can return `nil`** (when `x` is untyped `nil`). Calling any method on that `nil` panics. → Fix: check `if t == nil` first.
2. **`reflect.ValueOf(x)` never returns `nil`**. Safe to call any method — except `.IsNil()`, which panics on non-nillable kinds. → Fix: check `nillableKinds(v.Kind())` first.

## Why this matters

`nil` handling is the #1 source of reflection panics in Go. The language distinguishes between **three different "nil" states**, and they all look the same but behave completely differently:

| State | Example | `x == nil` | `reflect.TypeOf(x)` | `reflect.ValueOf(x).IsNil()` |
|-------|---------|-----------|---------------------|------------------------------|
| **Untyped nil** | `var x any = nil` | `true` | `nil` — calling `.Kind()` on this nil pointer panics | panics (invalid Value) |
| **Typed nil** | `var x any = (*int)(nil)` | `false` ← trap! | `*int` | `true` |
| **Non-nil value** | `var x any = 42` | `false` | `int` | panics (Kind is Int) |

> **Note on the untyped nil row:** `reflect.TypeOf(nil any)` returns `nil` — a nil `*reflect.rtype`, not a usable `reflect.Type`. Calling `.Kind()` on it dereferences nil and panics. That's why you must check `if t == nil` before calling `t.Kind()`.

## Can I call `.Kind()` after `TypeOf()` / `ValueOf()`?

| Function | Returns `nil`? | Safe to call `.Kind()` directly? | What to do instead |
|----------|---------------|----------------------------------|--------------------|
| `reflect.ValueOf(x)` | No — always returns a valid `reflect.Value` | ✅ Yes | None needed |
| `reflect.TypeOf(x)` | Yes — when `x` is untyped `nil` | ❌ No | Check `if t == nil` first |

```go
// Safe: ValueOf never returns nil
v := reflect.ValueOf(x)
k := v.Kind() // always works

// Unsafe: TypeOf can return nil
t := reflect.TypeOf(x)
if t == nil {
    // x was untyped nil
} else {
    k := t.Kind() // safe now
}
```

**The two rules to remember:**

1. **`reflect.TypeOf(x)` can return `nil`** → always check `if t == nil` before calling methods on it.
2. **`reflect.ValueOf(x)` never returns `nil`** → safe to call methods, but `.IsNil()` panics on non-nillable kinds (Int, String, Struct, etc.).


Standard `if x == nil` checks do **not** catch typed nils, and reflection methods like `.IsNil()` panic on the wrong kinds. This lesson teaches you to check safely.

## `== nil` vs `.IsNil()` — the key distinction

| Check | What it detects | Example |
|-------|----------------|---------|
| `x == nil` | **Untyped nil** — the interface itself is empty (no type, no data) | `var x any = nil` → `true` |
| `reflect.ValueOf(x).IsNil()` | **Typed nil** — the interface has a concrete type, but the underlying value is nil | `var x any = (*int)(nil)` → `true` |

These are **not interchangeable**:

```go
var p *int = nil
var x any = p

fmt.Println(x == nil)              // FALSE — the interface has type *int
fmt.Println(reflect.ValueOf(x).IsNil()) // TRUE — the underlying pointer is nil
```

That's why you need **both** checks in the safe pattern. Here `isNil` (lowercase) is our **custom helper** — it's not the same as `reflect.Value.IsNil()` (uppercase), which is the reflection package method that panics on non-nillable kinds:

```go
func isNil(x any) bool {
    if x == nil {
        return true // Catches untyped nil
    }
    v := reflect.ValueOf(x)
    if nillableKinds(v.Kind()) {
        return v.IsNil() // Catches typed nil (only safe on nillable kinds)
    }
    return false
}
```

## Example

```go
var x any = nil
t := reflect.TypeOf(x) // nil
if t == nil {
    fmt.Println("cannot call Kind()")
}

var p *int = nil
var xi any = p
fmt.Println(xi == nil)             // false — typed nil trap!
fmt.Println(reflect.ValueOf(xi).IsNil()) // true
```
