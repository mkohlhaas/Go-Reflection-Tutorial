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

## When to use this

Interface reflection matters wherever values cross abstraction boundaries:

- Plugin and DI systems checking `Implements` before storing or calling a dependency
- Inspecting values stored in `any` or interface types to recover their concrete value/type
- Dynamic callers invoking interface methods selected at runtime, including methods on pointer receivers

```go
type Greeter interface{ Greet() string }
type Person struct{ Name string }

func (p *Person) Greet() string { return "Hi, " + p.Name }

var g Greeter = &Person{Name: "Ada"}
v := reflect.ValueOf(&g).Elem()                                   // Kind == Interface
v.Elem().Type()                                                   // *main.Person
reflect.TypeFor[*Person]().Implements(reflect.TypeFor[Greeter]()) // true
```

// Explicit interface type
var g Greeter = &Person{Name: "Ada"}

// Type conversion (inferred)
g := Greeter(&Person{Name: "Ada"})

// Using any / interface{}
var g any = &Person{Name: "Ada"}
var g interface{} = &Person{Name: "Ada"}

// What doesn't work:
g := &Person{Name: "Ada"}  // g is *Person (concrete), not an interface
reflect.ValueOf(&g).Elem() // Kind == Ptr (points to *Person), NOT Interface

// The rule: reflect.ValueOf(&x).Elem() yields Kind == Interface iff x is an interface-typed variable.
// The explicit var g Greeter is just one way to declare that.

## Gotchas — read carefully

> **Note:** The typed vs untyped nil distinction is covered in depth in [Lesson 2](../02-nil-pitfalls/README.md). This section focuses on the interface-specific reflection behavior.

### The untyped nil ("truly nil") interface vs typed nil

These are **not** the same:

```go
var a any = nil                         // untyped nil ("truly nil") interface
var b Reader = (*StringReader)(nil)     // typed nil interface

reflect.TypeOf(a)             // nil
reflect.TypeOf(b)             // *main.StringReader — the concrete type!
reflect.ValueOf(a).IsValid()  // false
reflect.ValueOf(b).IsValid()  // true (Kind Ptr, IsNil() == true)

// To inspect the interface's type slot, take its address:
v := reflect.ValueOf(&b).Elem() // Kind Interface
v.IsNil()                       // false — the interface holds a type (type slot is populated)
v.Elem().IsNil()                // true  — the contained pointer is nil (value slot is nil)
```

#### Visual comparison

**Untyped nil** — `var a any = nil`

```mermaid
flowchart TB
    UI["interface a"]
    UT["Type slot: nil"]
    UV["Value slot: nil"]
    URC["a == nil → true"]
    UI --> UT & UV
    UI -.-> URC

    classDef default fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    classDef result fill:#ffebee,stroke:#b71c1c,stroke-width:2px
    class URC result
```

**Typed nil** — `var b Reader = (*StringReader)(nil)`

```mermaid
flowchart TB
    TI["interface b"]
    TT["Type slot: *StringReader"]
    TV["Value slot: nil"]
    TRC["b == nil → false!"]
    TI --> TT & TV
    TI -.-> TRC

    classDef default fill:#fff3e0,stroke:#e65100,stroke-width:2px
    classDef result fill:#ffebee,stroke:#b71c1c,stroke-width:2px
    class TRC result
```

### `reflect.ValueOf` unwraps

```go
var s any = "hello"
v := reflect.ValueOf(s)
v.Kind() // reflect.String, NOT reflect.Interface
```

If you need the interface `Kind`, take the address of the interface variable and call `Elem()`: `reflect.ValueOf(&s).Elem()`.

### Pointer-receiver methods

```go
type Reader interface { Read([]byte) (int, error) }
type StringReader struct{ data string }
func (r *StringReader) Read(p []byte) (int, error) { ... }

var sr StringReader{}
reflect.TypeFor[StringReader]().Implements(reflect.TypeFor[Reader]()) // false — method is on *StringReader
reflect.TypeFor[*StringReader]().Implements(reflect.TypeFor[Reader]()) // true
```

## Example

```go
var s any = "hello"
vs := reflect.ValueOf(&s).Elem() // Kind == Interface
vs.Elem().String()               // "hello"
```
