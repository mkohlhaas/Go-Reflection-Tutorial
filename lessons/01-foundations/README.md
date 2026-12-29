# Lesson 1: Foundations

**Run:** `make run-01-foundations`

## What you'll learn

- The two doorways into Go's `reflect` package:
  - `reflect.TypeOf(x)` → `reflect.Type` (describes the **type**)
  - `reflect.ValueOf(x)` → `reflect.Value` (describes the **value / data**)
- **Kind vs Type**: Kind is the category (`Int`, `Struct`, `Slice`, …); Type is the full identity, including package path and name for named types
- All common `reflect.Kind` values
- Nil `any` values: `reflect.TypeOf` returns `nil`, `reflect.ValueOf` returns an invalid `Value`
- Round-tripping: `reflect.Value → Interface() → concrete type assertion`

## Why `any` is the entry point

Go is statically typed, but an `any` (aka `interface{}`) value can hold any concrete type at runtime. It's a pair: a type pointer + a data pointer. Reflection lets you inspect that hidden concrete type and value.

Reflection always starts from an `any`. `reflect.TypeOf` and `reflect.ValueOf` are the entry points that extract what's inside.

## When to use `any` vs `interface{}`

In modern Go (1.18+), `any` is just an alias for `interface{}`. Use `any` when you mean the empty interface. Keep `interface{}` when talking about interface types in general (e.g. `io.Reader`, `error`).

## Example

```go
var x any = 42
t := reflect.TypeOf(x)  // int
v := reflect.ValueOf(x) // 42
```
