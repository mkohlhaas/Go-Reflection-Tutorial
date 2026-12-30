# Lesson 4: Inspecting Values

**Run:** `make run-04-inspecting-values`

## What you'll learn

- The `reflect.Value` interface: `Kind()`, `Type()`, `Interface()`
- `IsValid()` — detecting the zero `reflect.Value`
- `IsNil()` — works on pointers, slices, maps, channels, funcs, and interfaces
- `CanInterface()` — whether it's safe to call `Interface()` (unexported fields return `false`)
- `reflect.Zero(t)` — the zero value of any type
- Type assertions via reflection: `reflect.TypeAssert[T](v)` (or `v.Interface().(T)`)

## Key takeaway

`reflect.Value` holds the actual data. Use `Interface()` to get the value back as an `any`, or `reflect.TypeAssert[T](v)` to assert it to `T` with an `ok` result. Always check `CanInterface()` first for unexported fields, and `IsValid()` before using any operation's result.

## When to use this

Use `reflect.Value` when you have runtime data whose concrete type or shape is unknown:

- Reading values from `any` — config entries, template data, plugin results — with `TypeAssert`
- Handling optional/nil values with `IsValid` and `IsNil`
- Building generic helpers that safely inspect or recover values and respect `CanInterface` for unexported fields

```go
func asString(v any) (string, bool) {
    return reflect.TypeAssert[string](reflect.ValueOf(v))
}

s, ok := asString("hello") // "hello", true
_, ok = asString(42)       // "", false
```

## Gotchas

- `reflect.ValueOf(any)` unwraps one layer of interface — you get the concrete value, not an interface `Kind`
- Calling `Type()` or `Interface()` on an invalid (zero) `reflect.Value` panics; `Kind()` safely returns `reflect.Invalid` — guard with `IsValid()` before other operations
- `Interface()` on an unexported struct field panics — guard with `CanInterface()`
- `IsNil()` only works on pointer, slice, map, channel, func, and interface kinds; calling it on an `int` panics
- `reflect.TypeAssert[T](v)` is equivalent to `v.Interface().(T)`: it returns `(T, bool)` and fails with `ok == false` when the assertion does not hold

## Example

```go
v := reflect.ValueOf(42)
back := v.Interface().(int) // 42

s, ok := reflect.TypeAssert[string](reflect.ValueOf("hello")) // "hello", true
```
