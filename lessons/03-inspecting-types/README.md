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

## One `reflect.Type` interface for every kind

`reflect.Type` is a single interface that represents every Go type—`int`, `struct`, `slice`, `map`, `func`, and so on. There are no separate `IntType`, `StructType`, or `SliceType` types; the concrete implementation is internal, and the type's category is reported by `Kind()`.

The method set is shared across all kinds, so the compiler cannot reject a method that doesn't apply to the current kind. Each method checks the runtime `Kind` and either works or panics:

```go
t := reflect.TypeOf(42)
t.Kind()     // int
t.Elem()     // panic: Elem requires array, chan, map, pointer, or slice
t.NumField() // panic: NumField requires struct
```

| Methods | Valid kinds |
|---------|-------------|
| `Elem()` | array, chan, map, pointer, slice |
| `Len()` | array |
| `Key()` | map |
| `NumField()`, `Field()`, `FieldByIndex()` | struct |
| `In()`, `Out()`, `NumIn()`, `NumOut()`, `IsVariadic()` | func |

Methods describing identity and relationships—such as `Kind()`, `Name()`, `PkgPath()`, `String()`, `Comparable()`, `AssignableTo()`, and `Implements()`—apply broadly across kinds. As with `reflect.Value`, check `Kind()` before calling kind-specific methods.

Unlike `reflect.Value`, `reflect.Type` is read-only type metadata: it has no data accessors like `Int()`, `Float()`, or data-level `Len()`, and no addressability flags.

## When to use this

Use `reflect.Type` when type decisions happen at runtime:

- Dependency injection or plugin registries validating `Implements` / `AssignableTo`
- Serializers, ORMs, and tooling walking method sets or checking type identity
- Debugging named vs unnamed types and value-vs-pointer receiver method sets

```go
type Notifier interface{ Notify(string) error }
type EmailNotifier struct{}

func (*EmailNotifier) Notify(string) error { return nil }

notifierType := reflect.TypeFor[Notifier]()
reflect.TypeFor[*EmailNotifier]().Implements(notifierType) // true
reflect.TypeFor[EmailNotifier]().Implements(notifierType)  // false — pointer receiver
```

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

## Extra: value vs pointer receiver

**Core rule:**
- **Value receiver** `func (T) M()` → `M` belongs to both `T` and `*T`.
- **Pointer receiver** `func (*T) M()` → `M` belongs only to `*T`.

Embedded-method promotion, interface satisfaction, and `reflect.Type` method
counts all follow from this rule.

See [`pointer-receiver/`](./pointer-receiver) for a standalone example using an
all-pointer-receiver `Person` alongside this lesson's all-value-receiver
`Person`, including promoted methods and interface satisfaction. Its
[README](./pointer-receiver/README.md) explains the wide blast radius of this
one-character change (`p` → `p *Person`) and why Go recommends keeping receiver
types consistent.

Run it with:

```sh
make run-03-pointer-receiver
```
