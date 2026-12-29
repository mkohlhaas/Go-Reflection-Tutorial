# Lesson 7: Pointers

**Run:** `make run-07-pointers`

## What you'll learn

- `reflect.New(t)` — allocate a zero value of type `t`, returns a `*t` as a `reflect.Value`
- `Elem()` — dereference a pointer `reflect.Value`
- Nil pointers: `IsNil()` works on pointer `reflect.Value`s; `Elem()` on a nil pointer panics
- `Addr()` — get a pointer to an addressable value
- `Pointer()` / `UnsafePointer()` — the raw address (advanced; avoid unless needed)
- Pointer-to-pointer (`**int`) via `reflect.PtrTo()`
- The modify-via-pointer pattern: `reflect.ValueOf(&x).Elem().Field(...).SetX(...)`

## Key takeaway

`reflect.New` gives you a pointer to a freshly allocated zero value. Combined with `Elem()`, this is the standard way to create and populate values of types you only know at runtime.

## Gotchas

- `Elem()` on a non-pointer panics; `Elem()` on a nil pointer panics — check `Kind() == reflect.Ptr` and `!IsNil()` first
- `Pointer()` returns a `uintptr`, not a safe Go pointer — converting it back is fragile. Prefer `Addr()` and `Elem()` for normal pointer operations
- `reflect.New(t).Elem()` gives you a settable zero value of type `t` — useful for generic constructors
- `UnsafePointer()` breaks type safety. Only use it for `cgo` interop or pointer arithmetic you truly need

## Example

```go
pi := reflect.New(reflect.TypeOf(int(0))) // *int
pi.Elem().SetInt(42)                       // set through the pointer
```
