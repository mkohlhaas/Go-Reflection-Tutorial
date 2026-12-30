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

## When to use this

Use these checks at `any` boundaries and in reflective utilities:

- Public APIs or framework code receiving `any` from JSON, plugins, or callers
- Reflection helpers that may receive nil pointers, slices, maps, channels, funcs, or interfaces
- Tests comparing an `any` value to `nil` when it might contain a typed nil

```go
var p *int = nil
var x any = p

x == nil  // false — the interface holds type *int
isNil(x)  // true — the safe helper catches typed nil
```

## Why this matters

`nil` handling is the #1 source of reflection panics in Go. Untyped nil, typed nil, and typed non-nillable values all look similar but behave completely differently:

| State | Example | `x == nil` | `.TypeOf(x)` | `.ValueOf(x)` | `.IsNil()` |
|---|---|---|---|---|---|
| **Untyped nil** | `var x any = nil` | `true` | `nil` | Invalid zero `reflect.Value` | **Panics!** (invalid Value) |
| **Typed nil** | `var p *int = nil; var x any = p` | `false` | `*int` | Valid `reflect.Value` of kind `reflect.Pointer` | `true` |
| **Typed non-nil value** | `var x any = 0` | `false` | `int` | Valid `reflect.Value` of kind `reflect.Int` | **Panics!** (`int` is not nillable) |

The zero reflect.Value is Go's way of saying "there's nothing here" without using a nil pointer.

## Typed vs untyped nil

An interface holds **both a type and a value**. An interface holding a `nil` pointer is therefore **not equal to `nil`**.

**Untyped nil** — `var i any = nil`

```mermaid
flowchart TB
    UI["interface i"]
    UT["Type: nil"]
    UV["Value: nil"]
    URC["i == nil → true"]
    UI --> UT & UV
    UI -.-> URC

    classDef default fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    classDef result fill:#ffebee,stroke:#b71c1c,stroke-width:2px
    class URC result
```

**Typed nil** — `var p *int = nil; var i any = p`

```mermaid
flowchart TB
    TI["interface i"]
    TT["Type: *int"]
    TV["Value: nil"]
    TRC["i == nil → false!"]
    TI --> TT & TV
    TI -.-> TRC

    classDef default fill:#fff3e0,stroke:#e65100,stroke-width:2px
    classDef result fill:#ffebee,stroke:#b71c1c,stroke-width:2px
    class TRC result
```

Because `reflect.ValueOf(x)` boxes `x` into an `any` first, these cases behave very differently:

| State | Example | `v := reflect.ValueOf(x)` | `v.IsValid()` | `v.IsNil()` |
| --- | --- | --- | --- | --- |
| **Untyped nil** | `var x any = nil` | **Invalid** zero `reflect.Value` | `false` | **Panics!** (invalid Value) |
| **Typed nil** | `var p *int = nil; var x any = p` | **Valid** `reflect.Value` of kind `reflect.Pointer` | `true` | `true` |
| **Typed non-nil value** | `var x any = 0` | **Valid** `reflect.Value` of kind `reflect.Int` | `true` | **Panics!** (`int` is not nillable) |

- `v.IsNil()` panics on an invalid `reflect.Value` because there is no type information to tell whether the value can even be nil.
- A non-nillable type (such as `int`, `string`, or a struct) cannot hold a nil value at all; its interface is non-nil, but calling `v.IsNil()` still panics because `IsNil` is only valid for nillable kinds.
- **Safe pattern:** always check `v.IsValid()` first, then only call `v.IsNil()` when `v.Kind()` is one of `Chan`, `Func`, `Interface`, `Map`, `Ptr`, or `Slice`.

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

After the `x == nil` fast path, `reflect.ValueOf(x)` is guaranteed valid, so `isNil` doesn't need a separate `v.IsValid()` call; checking `IsValid()` explicitly before `Kind()`/`IsNil()` is the equivalent defensive pattern.
