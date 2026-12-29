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

| State | Example | `x == nil` | `.TypeOf(x)` | `.ValueOf(x)` | `.IsNil()` |
|---|---|---|---|---|---|
| **Untyped nil** | `var x any = nil` | `true` | `nil` | Invalid (zero `reflect.Value`) | ??? |
| **Typed nil** | `var x any = (*int)(nil)` | `false` (!!!) | `*int` | Valid `reflect.Value` | ??? |
| **Non-nil value** | `var x any = 42` | `false` | `int` | Valid `reflect.Value` | ??? |

The zero reflect.Value is Go's way of saying "there's nothing here" without using a nil pointer.

You need **both** checks in the safe pattern. Here `isNil` (lowercase) is our **custom helper** — it's not the same as `reflect.Value.IsNil()` (uppercase), which is the reflection package method that panics on non-nillable kinds:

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

For a deeper dive into typed nils in error interfaces (`errors.Is`/`As`/`Join`/`AsType`, custom `Is`/`As`), see [Lesson 16: Nil Types and Error Interfaces](../16-nil-and-errors).
