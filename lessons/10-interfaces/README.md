# Lesson 10: Interfaces

**Run:** `make run-10-interfaces`

## What you'll learn

- Unwrapping an interface: `reflect.ValueOf(&iface).Elem()` gives a `reflect.Value` whose `Kind` is `Interface`; `.Elem()` again unwraps it to the concrete value
- `reflect.ValueOf` always unwraps one layer of interface — you cannot get `Kind == Interface` from `reflect.ValueOf(x)` directly
- `reflect.TypeOf` returns the concrete type behind an interface
- Nil interface edge cases (see [Lesson 2](../02-nil-pitfalls/README.md) for the full treatment):
  - An **untyped nil** ("truly nil") `any` → `reflect.ValueOf` returns an invalid `Value`, and `TypeOf` is `nil`
  - A typed nil pointer in an interface → `ValueOf` is valid with `Kind == Ptr` and `IsNil() == true`; `TypeOf` returns the concrete pointer type
  - For an interface `Value` from `ValueOf(&typedNil).Elem()`: the interface itself is not nil (`IsNil() == false`), while `.Elem().IsNil()` is `true`
- Type assertions via reflection: `v.Interface().(T)`
- `Implements()` — checking if a type satisfies an interface
- Calling methods on interface values via reflection

## Key takeaway

Interfaces are the trickiest part of reflection. Remember: `reflect.ValueOf` unwraps one interface layer. An **untyped nil** ("truly nil") interface is the only one that yields an invalid `Value`; a typed nil (e.g. `var r Reader = (*StringReader)(nil)`) is a valid `Value` of pointer kind with `IsNil() == true`, and its **type slot** is non-nil.

To observe the interface slot itself, take the address of an interface variable
and call `Elem()` on the pointer: `reflect.ValueOf(&x).Elem()` (Kind Interface); a
second `.Elem()` unwraps it to the concrete value.

## Mental model: interface = type slot + value slot

Every interface value in Go is two words (two pointers):

```mermaid
flowchart LR
    subgraph IFACE["interface value (2 words)"]
        TS["Type slot\n(*_type)"]
        VS["Value slot\n(unsafe.Pointer)"]
    end
```

| Interface variable | Type slot | Value slot | Kind | `i == nil` | Description |
|----------|-----------|------------|------|------------|------------|
| `var i any = nil`  | `nil` | `nil` | *(invalid)* | **true** | untyped nil ("truly" nil)
| `var r Reader = (*StringReader)(nil)` | `*StringReader` | `nil` | `Ptr` | **false** | typed nil
| `var s any = "hello"` | `string` | `"hello"` | `String` | **false** | concrete value
| `var t Reader = &StringReader{...}` | `*StringReader` | ptr to struct | `Ptr` | **false** | concrete impl
| `var x io.Reader = os.Stdin` | `*os.File` | ptr to `os.File` | `Ptr` | **false** | concrete impl

## Why you can't get `Kind == Interface` directly from `ValueOf`

> **Note:** In the `Kind` column you don't find `Interface`!

**The reason:** `reflect.ValueOf(x any)` takes an `any` parameter. When you pass an interface variable to a function, Go assigns it to the parameter — and **assignment to an interface copies the (type, value) pair. It never "boxes an interface inside an interface."**

| Function arg | Static type | What gets passed to `any` | `ValueOf` sees |
|-------------|-------------|---------------------------|----------------|
| `i` | `any` | untyped nil (type slot: nil, value slot: nil) | **invalid Value** |
| `&i` | `*any` | `(*any, &i)` | `Ptr` (points to interface) |
| `r` | `Reader` | `(*StringReader, nil)` | concrete type `*StringReader` (Kind=Ptr, IsNil) |
| `&r` | `*Reader` | `(*Reader, &r)` | `Ptr` (points to interface) |
| `s` | `any` | `(string, "hello")` | concrete type `string` (Kind=String) |
| `&s` | `*any` | `(*any, &s)` | `Ptr` (points to interface) |
| `t` | `Reader` | `(*StringReader, ptr)` | concrete type `*StringReader` (Kind=Ptr) |
| `&t` | `*Reader` | `(*Reader, &t)` | `Ptr` (points to interface) |
| `x` | `io.Reader` | `(*os.File, ptr)` | concrete type `*os.File` (Kind=Ptr) |
| `&x` | `*io.Reader` | `(*io.Reader, &x)` | `Ptr` (points to interface) |

To access the interface itself you dereference the pointer with `.Elem()`.

| Function arg | .Elem() | .Kind() | .Type() |
|---|---|---|---|
| `&i` | invalid `Value` | `Invalid` | `nil` |
| `&r` | `Reader` interface | `Interface` | `Reader` |
| `&s` | `any` interface | `Interface` | `any` (or `interface{}`) |
| `&t` | `io.Reader` interface | `Interface` | `io.Reader` |
| `&x` | `io.Reader` interface | `Interface` | `io.Reader` |

The interface `Value` from `.Elem()` is **only invalid when the original interface was untyped nil**. For all typed interfaces - even typed nil's - you get a valid `Kind=Interface` Value with the interface type populated.

For example for `&s` (`any` interface):

```go
// You call .Elem() again on the interface Value:
var s any = "hello"
vs := reflect.ValueOf(&s).Elem()  // Kind == Interface, Type == any
concrete := vs.Elem()             // Kind == String, value = "hello"
concrete.String()                 // "hello"
```

**Rule:** `reflect.ValueOf(&x).Elem()` yields `Kind == Interface` iff `x` is an interface-typed variable.

```go
// 1. Explicit interface type
var g Greeter = &Person{Name: "Ada"}

// 2. Type conversion (inferred)
g := Greeter(&Person{Name: "Ada"})

// 3. Using any (interface{})
var g any = &Person{Name: "Ada"}

// What doesn't work:
g := &Person{Name: "Ada"}  // g is *Person (concrete), not an interface
reflect.ValueOf(&g).Elem() // Kind == Ptr (points to *Person), NOT Interface
```

## Gotchas

> **Note:** The typed vs untyped nil distinction is covered in depth in [Lesson 2](../02-nil-pitfalls/README.md). This section focuses on the **interface-specific reflection behavior** when you have a `reflect.Value` of `Kind == Interface`.

### 1. Interface Value from a typed nil

When you have an interface `Value` from `ValueOf(&typedNil).Elem()`:

```go
var b Reader = (*StringReader)(nil)     // typed nil interface
v := reflect.ValueOf(&b).Elem()         // Kind == Interface

v.IsNil()        // false — the interface holds a type (type slot is populated)
v.Elem().IsNil() // true  — the contained pointer is nil (value slot is nil)
```

This is different from Lesson 2's cases because `v` here is a **reflect.Value representing the interface itself** (both slots), not the concrete value unwrapped by `ValueOf`.

### 2. Pointer-receiver methods

```go
type Reader interface { Read([]byte) (int, error) }
type StringReader struct{ data string }
func (r *StringReader) Read(p []byte) (int, error) { ... }

var sr StringReader{}
reflect.TypeFor[StringReader]().Implements(reflect.TypeFor[Reader]())  // false — method is on *StringReader
reflect.TypeFor[*StringReader]().Implements(reflect.TypeFor[Reader]()) // true
```
