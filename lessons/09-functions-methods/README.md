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

## When to use this

Call directly when the function and argument types are known at compile time (`add(3, 4)`). Reflection helps when they aren't.

### Registry/plugin dispatch

Functions are stored as `any` in a map and selected at runtime:

```go
handlers := map[string]any{
    "add": func(a, b int) int { return a + b },
}

fn := handlers[name]        // only known as any
args := []any{3, 4}         // e.g. parsed from JSON, CLI flags, or config
result := Invoke(fn, args...) // 7 when name == "add"
```

### Method invocation by name

A method is discovered with `MethodByName` and called with runtime arguments:

```go
type Service struct{}

func (Service) Add(a, b int) int { return a + b }

func dispatch(service any, method string, args ...any) any {
    v := reflect.ValueOf(service)
    m := v.MethodByName(method)
    if !m.IsValid() {
        panic("unknown method: " + method)
    }

    reflectArgs := make([]reflect.Value, len(args))
    for i, arg := range args {
        reflectArgs[i] = reflect.ValueOf(arg)
    }
    return m.Call(reflectArgs)[0].Interface()
}

// dispatch(Service{}, "Add", 3, 4) == 7
```

### Adapters over unknown signatures

Helpers like `Invoke(fn any, args ...any)` receive arbitrary functions and values whose types are only known at runtime:

```go
var fn any = func(a, b int) int { return a + b }
args := []any{3, 4}

result := Invoke(fn, args...) // 7
```

In all these cases the concrete function and argument types are not statically known, so `ValueOf(...).Call(...)` is required. The local function literal used in this lesson's Example is just a simple way to demonstrate the mechanics.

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
