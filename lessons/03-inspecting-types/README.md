# Lesson 3: Inspecting Types

**Run:** `make run-03-inspecting-types`

## What you'll learn

- The `reflect.Type` interface: `Kind()`, `Name()`, `PkgPath()`, `String()`
- Named vs unnamed types (e.g. `type myInt int`)
- Composite kinds: slices, arrays, maps, pointers, structs, funcs, channels, interfaces
- Method sets: `NumMethod()`, `Method(i)`, `MethodByName()`
- Promoted methods from embedded/anonymous struct fields
- `Comparable()` — which types can be compared with `==`
- `Implements()` — checking if a type satisfies an interface
- Type identity and `AssignableTo()`

## Key takeaway

`reflect.Type` describes a type's shape and identity, including its full method set. Use it to answer questions like "what methods does this type have?" or "does this type implement that interface?"

## Gotchas

- `Name()` is empty for unnamed types (slices, maps, anonymous structs, `[]int`)
- `PkgPath()` is empty for built-in types (`int`, `string`) and for the empty interface `any`
- Methods are returned **sorted by name**, so don't rely on `Method(i)` for a specific method — use `MethodByName()` instead
- `Implements()` checks the method set; a type with only pointer-receiver methods does **not** implement the interface when the value is non-pointer

## Example

```go
type myInt int
reflect.TypeFor[myInt]().Name()   // "myInt"
reflect.TypeFor[myInt]().PkgPath() // "main"
reflect.TypeFor[[]int]().Name()     // "" (unnamed)
```
