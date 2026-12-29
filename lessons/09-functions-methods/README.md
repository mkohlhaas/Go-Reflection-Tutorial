# Lesson 9: Functions and Methods

**Run:** `make run-09-functions-methods`

## What you'll learn

- Inspecting function signatures: `NumIn()`, `NumOut()`, `In(i)`, `Out(i)`, `IsVariadic()`
- Calling functions: `reflect.ValueOf(fn).Call([]reflect.Value{...})`
- Calling variadic functions: `CallSlice()`
- Calling methods on structs: `MethodByName()`, `Method(i)`
- `reflect.MakeFunc()` — create a function at runtime with a custom body
- A generic `Invoke()` helper for calling any function by `any`

## Key takeaway

`Call` invokes a function with `[]reflect.Value` arguments and returns `[]reflect.Value` results. `MakeFunc` lets you build closures at runtime that match a given function type.

## Gotchas

- Methods are returned **sorted by name** — don't rely on `Method(i)` for a specific method; use `MethodByName()`
- `Call` panics if the argument count or types don't match exactly — validate with `NumIn()` / `In(i)` first
- For variadic functions, `Call` accepts individual arguments (it builds the slice), while `CallSlice` takes a single slice argument containing the variadic elements; the `Invoke` helper uses `Call`, so pass variadic values individually
- `MakeFunc`'s callback receives `[]reflect.Value` and must return `[]reflect.Value` — convert between `int64` (from `.Int()`) and your concrete types as needed
- Function values created with `MakeFunc` are not inlinable and have reflection call overhead — don't use them in hot paths

## Example

```go
fn := reflect.ValueOf(func(a, b int) int { return a + b })
results := fn.Call([]reflect.Value{reflect.ValueOf(3), reflect.ValueOf(4)})
// results[0].Interface() == 7
```
