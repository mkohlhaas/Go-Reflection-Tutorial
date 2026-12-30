# Lesson 12: Creating Types at Runtime

**Run:** `make run-12-creating-types`

## What you'll learn

- `reflect.Zero(t)` — zero value of type `t`
- `reflect.New(t)` — pointer to a zero value
- Type composition: `SliceOf`, `ArrayOf`, `PointerTo`, `MapOf`, `FuncOf`, `ChanOf`
- `reflect.StructOf` with `reflect.StructField` — build struct types at runtime, including:
  - Field names, types, and tags
  - Exported vs unexported (`PkgPath` empty = exported)
  - Anonymous / embedded fields (`Anonymous: true`)
- `reflect.MakeFunc` with `FuncOf` types — create functions at runtime
- A generic `NewOf(example)` helper — reflection-based "new T"

## Key takeaway

You can construct entirely new types and values at runtime with `reflect.StructOf` and friends. This powers things like ORMs, mock generators, and dynamic API clients.

## Gotchas

- `reflect.New(t).Elem()` gives you a settable zero value — this is the idiomatic way to create a value of a runtime type
- `PkgPath` controls export status: empty means exported, non-empty means unexported
- Unexported fields created via `StructOf` can't be read with `Interface()` — use typed accessors (`.Int()`, `.String()`) instead
- `reflect.FuncOf`'s variadic flag controls whether the last parameter is `...T`
- Types created with `reflect` are not usable with type assertions or type switches directly — you must go through `reflect.Value` methods

## When to use this

`StructOf` and friends are powerful but rare in application code. They're most useful for:
- Code generators that emit Go source
- ORMs and schema-driven APIs
- Mock / stub generation
- Dynamic plugin systems

For most application code, prefer concrete types or generics.

## Example

```go
t := reflect.StructOf([]reflect.StructField{
    {Name: "ID", Type: reflect.TypeFor[int](), PkgPath: ""},
    {Name: "Name", Type: reflect.TypeFor[string](), PkgPath: ""},
})
v := reflect.New(t).Elem()
v.FieldByName("ID").SetInt(42)
```
