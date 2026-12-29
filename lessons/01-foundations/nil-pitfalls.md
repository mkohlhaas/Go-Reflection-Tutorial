# Nil Interface Pitfalls

**Part of Lesson 1: Foundations**

Reflecting on `nil` values in Go is a classic source of runtime panics because **Go distinguishes between a truly empty interface (`nil`) and an interface holding a typed `nil` pointer**.

## 1. Calling `.Kind()` on a nil `reflect.Type` panics

If you pass an untyped `nil` (or an uninitialized `any` variable) into `reflect.TypeOf(x)`, it returns `nil`. Calling `.Kind()` on that result immediately crashes your program.

```go
var x any = nil
t := reflect.TypeOf(x) // Returns nil!
// t.Kind()            // PANIC: runtime error: invalid memory address or nil pointer dereference
```

**Fix:** Always check `if t == nil` (or `if !v.IsValid()` when using `reflect.ValueOf`) before calling `.Kind()`.

## 2. Typed `nil` vs. Untyped `nil` (the "Non-Nil Nil" trap)

If you assign a `nil` pointer to an `any` variable, the interface itself is **not** `nil` — it holds type metadata (`*int`) with a `nil` value.

```go
var p *int = nil
var x any = p

fmt.Println(x == nil)             // false! (It has a concrete type: *int)
fmt.Println(reflect.TypeOf(x))    // *int
fmt.Println(reflect.ValueOf(x).IsNil()) // true
```

**The pitfall:** Standard `if x == nil` checks fail here. You have to use `reflect.ValueOf(x).IsNil()` to catch typed `nil` values.

## 3. Calling `.IsNil()` on non-nillable kinds panics

Once you start using `.IsNil()` to catch typed `nil` pointers, you hit the next trap: **`.IsNil()` panics if called on a type that cannot be `nil`** (like an `int`, `string`, or `struct`).

```go
v := reflect.ValueOf(42)
// v.IsNil() // PANIC: reflect: call of reflect.Value.IsNil on int Value
```

**Fix:** Only call `.IsNil()` after verifying the `Kind` is one of the six nillable kinds in Go: `chan`, `func`, `interface`, `map`, `ptr`, or `slice`.

---

## Safe pattern for checking any `nil`

To safely check if *anything* passed as `any` is `nil` without panicking, combine all three checks:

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

Usage:

```go
fmt.Println(isNil(nil))                    // true
fmt.Println(isNil((*int)(nil)))            // true (typed nil)
fmt.Println(isNil(42))                     // false
fmt.Println(isNil("hello"))                // false
```

## Summary table

| Scenario | `x == nil` | `reflect.TypeOf(x)` | `reflect.ValueOf(x).IsNil()` |
|----------|-----------|---------------------|------------------------------|
| Untyped `nil` (`var x any = nil`) | `true` | `nil` | `ValueOf` returns invalid `Value` |
| Typed `nil` (`var x any = (*int)(nil)`) | `false` | `*int` | `true` |
| Non-nil value (`var x any = 42`) | `false` | `int` | Panics (kind is `Int`, not nillable) |
