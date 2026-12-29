# Lesson 15: Nil Interface Pitfalls

**Run:** `make run-02-nil-pitfalls`

## What you'll learn

The three classic nil-related panics when using Go's `reflect` package:

1. **`.Kind()` on a nil `reflect.Type` panics** — `reflect.TypeOf(nil any)` returns `nil`, and calling `.Kind()` on it crashes
2. **Typed nil vs untyped nil** — `var x any = (*int)(nil)` is **not** `nil`; `x == nil` returns `false`
3. **`.IsNil()` on non-nillable kinds panics** — calling `.IsNil()` on an `int`, `string`, or `struct` kind crashes

Plus a safe `isNil` helper that combines all three checks into one panic-free function.

## Why this matters

`nil` handling is the #1 source of reflection panics in Go. The language distinguishes between:
- An untyped `nil` interface (no type, no data)
- A typed `nil` pointer wrapped in an interface (has type metadata, but nil data)

Standard `if x == nil` checks do **not** catch typed nils, and reflection methods like `.IsNil()` panic on the wrong kinds. This lesson teaches you to check safely.

## The safe pattern

```go
func isNil(x any) bool {
    if x == nil {
        return true // Catches untyped nil
    }
    v := reflect.ValueOf(x)
    switch v.Kind() {
    case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
        return v.IsNil() // Safely catches typed nil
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
