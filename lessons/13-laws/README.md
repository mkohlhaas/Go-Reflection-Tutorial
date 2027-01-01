# Lesson 13: The Three Laws of Reflection

**Run:** `make run-13-laws`

## What you'll learn

The three laws from the official Go blog post ("The Laws of Reflection"):

1. **Reflection goes from interface value → reflection object → interface value.**
   - `reflect.TypeOf` / `reflect.ValueOf` extract a `reflect.Type` / `reflect.Value` from an interface
   - `.Interface()` converts a `reflect.Value` back to an `any`

2. **To modify a reflection object, the value must be settable.**
   - `reflect.ValueOf(n)` is not settable
   - `reflect.ValueOf(&n).Elem()` is settable

3. **To modify a struct field, the field must be exported AND its parent must be settable.**
   - Exported field + settable parent → `CanSet() == true`
   - Unexported field → never settable (`CanInterface()` is `false`)

Plus a reusable `SetFieldByName(obj, name, value)` helper that enforces all three laws safely with error returns instead of panics.

## What is a “reflection object”?

The Laws use *reflection object* for the `reflect` values you cross into and back out of. There are two:

| Reflection object | What it represents | How you get it | Back to ordinary Go |
|---|---|---|---|
| `reflect.Type` | Type metadata: kind, name, fields, methods | `reflect.TypeOf(x)`, `reflect.TypeFor[T]()` | Already describes a type; no `Interface()` method |
| `reflect.Value` | Runtime value + type + flags | `reflect.ValueOf(x)`, `reflect.Zero(t)`, `reflect.New(t)`, field/index access | `v.Interface()` |

They are complements, not alternatives: a `Value` has a `Type()` that returns its `reflect.Type`, and a `Type` can be used to create values. Both cover every kind (there is no separate `IntType`, `StructType`, etc.), and both have kind-specific methods that check `Kind()` at runtime and panic if called on the wrong kind—see [Lesson 1](../01-foundations/README.md#one-reflectvalue-type-for-every-kind) and [Lesson 3](../03-inspecting-types/README.md#one-reflecttype-interface-for-every-kind).

`reflect.StructField`, `reflect.Method`, and `reflect.StructTag` are **metadata descriptors** returned while inspecting a `Type`; they describe type shape rather than representing a value you can inspect or modify. Also note that Law 2's settability requirement applies to `reflect.Value`, not `reflect.Type`.

## Key takeaway

These three laws are the complete mental model for reflection. If a reflection operation panics, it's almost always a violation of one of them.

> **Note:** The mechanics behind these laws were introduced in earlier lessons:
> - **Law 1** (interface → reflection → interface): [Lesson 4](../04-inspecting-values/README.md) (`ValueOf`/`TypeOf`, `.Interface()`), [Lesson 10](../10-interfaces/README.md) (interface unwrapping)
> - **Law 2** (settability required): [Lesson 6](../06-settability/README.md) (entire lesson on settability)
> - **Law 3** (exported field + settable parent): [Lesson 6](../06-settability/README.md) (settability chain, exported fields)
> 
> This lesson synthesizes them into the canonical "Three Laws" framework from the Go blog post and provides a reusable `SetFieldByName` helper.

## When to use this

The laws matter whenever you write or debug reflective code:

- Building safe reflection utilities that set fields or call methods without panicking
- Implementing formatters, serializers, or ORM mapping code
- Diagnosing panics caused by unexported fields, non-addressable values, or nil interfaces

```go
type User struct{ Name string }

u := User{}
v := reflect.ValueOf(&u).Elem()
v.FieldByName("Name").SetString("Ada") // settable + exported → OK

reflect.ValueOf(u).FieldByName("Name").CanSet() // false — non-addressable copy
```

## Quick reference

| Operation | Requires |
|-----------|----------|
| `reflect.TypeOf(x)` / `reflect.ValueOf(x)` | `x` is an `any` |
| `v.Interface()` | `v.CanInterface()` |
| `v.SetX(...)` | `v.CanSet()` |
| `v.Field(i).SetX(...)` | Field exported AND parent `CanSet()` |
| `v.MapIndex(k)` | Returns invalid `Value` for missing keys; result is never settable or addressable — use `SetMapIndex` to mutate |
| `v.Elem()` | `v.Kind()` is `Ptr` or `Interface`; nil pointers/interfaces return a zero `Value` (not a panic) |

## Example

```go
// Safe field setter that follows the three laws
err := SetFieldByName(&obj, "FieldName", newValue)
```
