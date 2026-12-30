# Lesson 8: Pointers

**Run:** `make run-08-pointers`

## What you'll learn

- `reflect.New(t)` — allocate a zero value of type `t`, returns a `*t` as a `reflect.Value`
- `Elem()` — dereference a pointer `reflect.Value`
- Nil pointers: `IsNil()` works on pointer `reflect.Value`s; `Elem()` on a nil pointer returns an invalid zero `Value` (no panic) — check `IsValid()` before using it
- `Addr()` — get a pointer to an addressable value
- `Pointer()` — the raw address as a `uintptr` (advanced; `UnsafePointer()` is the related unsafe variant; avoid unless needed)
- Pointer-to-pointer (`**int`) via `reflect.PointerTo()`
- The modify-via-pointer pattern: `reflect.ValueOf(&x).Elem().Field(...).SetX(...)`

## Key takeaway

`reflect.New` gives you a pointer to a freshly allocated zero value. Combined with `Elem()`, this is the standard way to create and populate values of types you only know at runtime.

## When to use this

Pointer reflection is useful when allocating and populating values whose type is known only at runtime:

- Dependency injection containers, decoders, and generic factories creating values with `reflect.New`
- Generic constructors returning a settable zero value with `New(t).Elem()`
- Traversing optional pointer fields while distinguishing nil pointers from invalid `Elem()` results

```go
func NewValue(t reflect.Type) reflect.Value {
    return reflect.New(t).Elem() // settable zero value of type t
}

n := NewValue(reflect.TypeFor[int]())
n.SetInt(42) // 42
```

## Gotchas

- `Elem()` on a non-pointer panics; `Elem()` on a nil pointer returns a zero `Value` (not a panic) — check `Kind() == reflect.Pointer`, `!IsNil()`, and `IsValid()` before using the result
- `Pointer()` returns a `uintptr`, not a safe Go pointer — converting it back is fragile. Prefer `Addr()` and `Elem()` for normal pointer operations
- `reflect.New(t).Elem()` gives you a settable zero value of type `t` — useful for generic constructors
- `UnsafePointer()` breaks type safety. Only use it for `cgo` interop or pointer arithmetic you truly need

## Example

```go
pi := reflect.New(reflect.TypeFor[int]()) // *int
pi.Elem().SetInt(42)                       // set through the pointer
```
