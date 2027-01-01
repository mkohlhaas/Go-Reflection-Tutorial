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

> **Reflection happens at runtime.** Unlike generics (resolved at compile time) or type switches (checked at compile time), the `reflect` package inspects and manipulates values **while the program is running**. You give it an `any`, and it tells you the concrete `Type` and `Kind` that exist in memory at that moment.

## One `reflect.Value` type for every kind

`reflect.Value` is a single concrete struct that can wrap any Go value—an `int`, `struct`, `slice`, `map`, `chan`, `func`, and so on. There are no separate `IntValue`, `StructValue`, or `SliceValue` types: the wrapped value's category is stored at runtime and reported by `Kind()`.

All reflection methods belong to that one `reflect.Value` type, so the method set does not change with the wrapped value's kind. Instead, each method checks the value's runtime `Kind` and either works or panics:

```go
v := reflect.ValueOf(42)
v.Int()  // 42
v.Len()  // panic: call of reflect.Value.Len on int Value

s := reflect.ValueOf([]int{1, 2})
s.Len()  // 2
s.Int()  // panic: call of reflect.Value.Int on slice Value
```

Because reflection code compiles against a single `reflect.Value` type, the compiler cannot reject wrong-kind method calls. You must check `Kind()` first and only call methods valid for that kind. Common groups:

| Methods | Valid kinds |
|---------|-------------|
| `Int()`, `Uint()`, `Float()`, `Bool()` | matching scalar kinds |
| `Len()` | array, chan, map, slice, string |
| `Index()` | array, slice, string |
| `Field()`, `FieldByIndex()` | struct |
| `MapIndex()`, `MapKeys()` | map |
| `Elem()` | interface, pointer |
| `Send()`, `Recv()`, `Close()` | chan |
| `Call()` | func |
| `IsNil()` | chan, func, interface, map, pointer, slice |

`Value.String()` is a special case: it does not panic for other kinds, but returns a descriptive string such as `<int Value>` instead of the underlying value.

`reflect.Type` follows the same pattern: it is a single interface covering every kind, and kind-specific methods such as `NumField()` and `Elem()` panic when the runtime `Kind` doesn’t support them. See [Lesson 3](../03-inspecting-types/README.md#one-reflecttype-interface-for-every-kind) for details.

## When to use `any` vs `interface{}`

In modern Go (1.18+), `any` is just an alias for `interface{}`. Use `any` when you mean the empty interface. Keep `interface{}` when talking about interface types in general (e.g. `io.Reader`, `error`).


## When to use this

Reach for reflection when a value only exists as `any` and you need to inspect its runtime type or kind:

- Logging, debugging, and formatting helpers that describe arbitrary values
- Decoders, serializers, and plugin APIs that accept `any`
- Debugging why two values share a kind but have different named types

```go
func describe(x any) string {
    return fmt.Sprintf("type=%v kind=%v", reflect.TypeOf(x), reflect.ValueOf(x).Kind())
}

describe(42)         // type=int kind=int
describe([]string{}) // type=[]string kind=slice
```

If the concrete type is already known statically, prefer normal Go code, `%T`, type switches, or generics.

## Key Takeaways

- **Underlying Categories**: While `[]int` and `[]string` are different *types*, they share the same *Kind* (`slice`). Similarly, `&struct{}{}` has the type `*struct {}` (a pointer to an empty struct), so its Kind is `ptr`.
- **Arrays vs. Slices**: `[3]int` has a fixed size, making its Kind `array`, whereas `[]int` is dynamically sized, making its Kind `slice`.
- **Interface Unwrapping**: Passing `any(42)` wraps the integer `42` inside an interface, but `reflect.TypeOf` looks past the interface wrapper to inspect the concrete value inside—resulting in `int` rather than `interface`.

- **`%T`** is Go's built-in formatting verb specifically designed to print the Go-syntax representation of a value's type (under the hood, the `fmt` package actually calls `reflect.TypeOf(x)` to get this string).
- **`-15`** simply pads the output with spaces on the right so the column is 15 characters wide, keeping the `->` arrows neatly aligned.

```go
	showKind := func(x any) {
		fmt.Printf("%-15T -> Kind: %v\n", x, reflect.TypeOf(x).Kind())
	}
```

For example, if you define your own custom type like `type UserID int`, the first column (`%T`) will print **`main.UserID`** (its exact Type), while the second column (`Kind()`) will print **`int`** (what it actually is underneath).

## Example

```go
var x any = 42
t := reflect.TypeOf(x)  // int
v := reflect.ValueOf(x) // 42
```

For deeper nil-interface pitfalls, see [Lesson 2: Nil Interface Pitfalls](../02-nil-pitfalls).
