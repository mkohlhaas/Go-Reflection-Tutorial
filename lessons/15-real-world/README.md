# Lesson 15: Real-World Examples

**Run:** `make run-15-real-world`

## What you'll learn

Four practical examples combining everything from earlier lessons:

1. **Tag-based marshaling** — a minimal JSON-like serializer for flat structs that reads `json` struct tags, quotes strings, and skips unexported fields and `-` tags (`omitempty` is not implemented; not a replacement for `encoding/json`)
2. **Dynamic method invocation** — call a method by name at runtime with argument type-checking, variadic support, and value/pointer receivers
3. **Generic sort by field name** — sort a slice of structs by numeric or string fields, returning errors for unsupported kinds or nil pointer elements
4. **Struct-to-map conversion** — recursively convert a struct's exported fields to `map[string]any` (nested structs only; pointers/slices are stored as-is)

## Key takeaway

These are realistic patterns: tag-based serialization (like JSON/XML), plugin systems that call methods by name, generic data processing, and debugging/dump utilities. Reflection shines when you need to work with types you don't know at compile time.

## The examples

| Example | Concepts used |
|---------|--------------|
| Tag-based marshaler | Struct fields, tags, `CanInterface`, exported-only filtering |
| Dynamic method call | `MethodByName`, `Call`, `AssignableTo`, arg validation |
| Sort by field | `FieldByName`, `sort.Slice`, numeric/string comparison |
| Struct to map | Recursion, nested structs, unexported field skipping |

## When reflection fits

Reflection is a good fit when:

- You're serializing/deserializing based on struct tags
- You're building a plugin or extension system with unknown types
- You're writing generic data-processing utilities
- You're building an ORM, mock generator, or codegen tool

## When to avoid it

- Hot paths where every nanosecond counts
- Simple type switching — use a type switch instead
- When generics can express what you need (Go 1.18+)

## Example

```go
s, err := Marshal(product) // {"id": 101, "name": "Widget", "price": 9.99}
res, err := CallMethodByName(svc, "GetUser", 42) // "user-42"
```
