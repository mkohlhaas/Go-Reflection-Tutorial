# Lesson 5: Structs Deep Dive

**Run:** `make run-05-structs`

## What you'll learn

- `NumField()`, `Field(i)`, `FieldByName()`, `FieldByIndex()` — reading struct fields
- Struct tags: `reflect.StructTag`, `Tag.Get(key)` for `json`, `xml`, etc.
- Anonymous / embedded fields and promoted fields
- `NumMethod()`, `MethodByName()` — methods on structs
- Unexported fields: `CanInterface()` is `false`, `Interface()` panics
- `Field.Offset` — byte offset of a field (advanced)

## Key takeaway

Structs are the most common reflection target. You can enumerate fields, read their tags (e.g. `json:"name"`), and navigate into nested or embedded fields with `FieldByIndex`.

## When to use this

Struct reflection shows up whenever field names or tags drive behavior:

- JSON/YAML/TOML encoders and decoders reading struct tags
- Validation, form binding, and configuration loaders mapping data to fields
- Generic diff, debug, or conversion tools traversing nested and embedded fields

```go
type Product struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

field, _ := reflect.TypeFor[Product]().FieldByName("Name")
jsonName := field.Tag.Get("json") // "name"
```

## Gotchas

- `FieldByIndex(path)` navigates nested fields: build `path` from `StructField.Index` slices rather than hardcoding indexes
- Unexported fields can be **read** via `.Int()` / `.String()` etc., but `Interface()` panics — use the typed accessors instead
- Anonymous fields are accessible by their type name via `FieldByName`
- Struct tags are raw strings — use `reflect.StructTag.Get()` to parse them properly (it handles the `key:"value"` syntax including multiple space-separated tags)

## Example

```go
tag := reflect.TypeFor[Person]().Field(i).Tag
jsonName := tag.Get("json") // "name"
```
