# Lesson 4: Inspecting Values

**Run:** `make run-04-inspecting-values`

## What you'll learn

- The `reflect.Value` interface: `Kind()`, `Type()`, `Interface()`
- `IsValid()` — detecting the zero `reflect.Value`
- `IsNil()` — works on pointers, slices, maps, channels, funcs, and interfaces
- `CanInterface()` — whether it's safe to call `Interface()` (unexported fields return `false`)
- `reflect.Zero(t)` — the zero value of any type
- Type assertions via reflection: `v.Interface().(T)`

## Key takeaway

`reflect.Value` holds the actual data. Use `Interface()` to get the value back as an `any`, but always check `CanInterface()` first for unexported fields, and `IsValid()` before using any operation's result.

## Gotchas

- `reflect.ValueOf(any)` unwraps one layer of interface — you get the concrete value, not an interface `Kind`
- Calling `Type()` or `Interface()` on an invalid (zero) `reflect.Value` panics; `Kind()` safely returns `reflect.Invalid` — guard with `IsValid()` before other operations
- `Interface()` on an unexported struct field panics — guard with `CanInterface()`
- `IsNil()` only works on pointer, slice, map, channel, func, and interface kinds; calling it on an `int` panics

## Example

```go
v := reflect.ValueOf(42)
back := v.Interface().(int) // 42
```
