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

## Mental model: interface = type slot + value slot

Every interface value in Go is two words (two pointers):

```
┌─────────────────────────────────────┐
│ interface value (2 words)           │
├──────────────────┬──────────────────┤
│ Type slot        │ Value slot       │
│ (*_type)         │ (unsafe.Pointer) │
└──────────────────┴──────────────────┘
```

| Scenario | Type slot | Value slot | `i == nil` |
|----------|-----------|------------|------------|
| `var i any = nil` | `nil` | `nil` | **true** |
| `var r Reader = (*StringReader)(nil)` | `*StringReader` | `nil` | **false** |
| `var s any = "hello"` | `string` | `"hello"` | **false** |
| `var r Reader = &StringReader{...}` | `*StringReader` | ptr to struct | **false** |

**`i == nil` is true only when BOTH slots are nil.** A typed nil has a populated type slot — it's not nil.

This model explains everything:
- `reflect.ValueOf(x)` unwraps → you see the **value slot** content
- `reflect.ValueOf(&iface).Elem()` → you see the **interface itself** (both slots)
- `.IsNil()` on interface Value → checks if **type slot** is nil
- `.Elem().IsNil()` → checks if **value slot** is nil (for pointers)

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

Variable must have an interface type, e.g.

```go
// Explicit interface type
var g Greeter = &Person{Name: "Ada"}

// Type conversion (inferred)
g := Greeter(&Person{Name: "Ada"})

// Using any (interface{})
var g any = &Person{Name: "Ada"}

// What doesn't work:
g := &Person{Name: "Ada"}  // g is *Person (concrete), not an interface
reflect.ValueOf(&g).Elem() // Kind == Ptr (points to *Person), NOT Interface
```

The rule: `reflect.ValueOf(&x).Elem()` yields `Kind == Interface` iff `x` is an interface-typed variable.

### `reflect.ValueOf` unwraps to the concrete value

```go
var s any = "hello"
v := reflect.ValueOf(s)
v.Kind() // reflect.String, NOT reflect.Interface
```

If you need the interface `Kind`, take the address of the interface variable and call `Elem()`: `reflect.ValueOf(&s).Elem()`.

`reflect.ValueOf(x)` gives you the **concrete value** stored inside the interface, not the interface itself:

```go
var r Reader = &StringReader{data: "hello"}
v := reflect.ValueOf(r)  // v.Kind() == ptr, v.Type() == *StringReader
```

`v` is the concrete `*StringReader` pointer — the "actual data" the interface holds.

But note: that concrete value might itself be a pointer. So you often need a second `.Elem()` to reach the struct:

```go
v := reflect.ValueOf(r)        // Kind == ptr (the *StringReader)
concrete := v.Elem()           // Kind == struct (the StringReader)
```

| Expression | Kind | What you get |
|------------|------|--------------|
| `reflect.ValueOf(r)` | `Ptr` | The pointer value inside the interface |
| `.Elem()` on that | `Struct` | The actual struct data |
| `reflect.ValueOf(&r).Elem()` | `Interface` | The interface value itself |

So "unwraps one layer" = gives you the dynamic value, but that value might be a pointer requiring another deref.

### Why you can't get `Kind == Interface` directly from `ValueOf`

```go
var s any = "hello"
v := reflect.ValueOf(s)
v.Kind()  // reflect.String  ← NOT reflect.Interface!
```

`reflect.ValueOf(s)` receives `s` as an `any` parameter. **Go automatically unwraps the interface** when you pass it to a function. So `ValueOf` never sees the interface — it sees the concrete `string` inside.

**The workaround:** To get a `reflect.Value` whose `Kind() == Interface`, you must **take the address of the interface variable first**:

```go
var s any = "hello"
v := reflect.ValueOf(&s).Elem()  // Kind == Interface
```

| Step | Expression | Kind |
|------|------------|------|
| 1 | `&s` | `*any` (pointer to interface) |
| 2 | `reflect.ValueOf(&s)` | `Ptr` (points to interface) |
| 3 | `.Elem()` | `Interface` (the interface itself) |

Now you have a `reflect.Value` representing the **interface value itself** — you can call `.Elem()` on it again to get the concrete value, check `.IsNil()`, etc.

### What actually gets passed to `any` — the key insight

When you call `reflect.ValueOf(x)`, the argument `x` is first assigned to an `any` parameter. **Assignment to an interface copies the (type, value) pair** — it never "boxes an interface inside an interface."

| Your expression | Static type | What gets passed to `any` | `ValueOf` sees |
|-----------------|-------------|---------------------------|----------------|
| `r` | `io.Reader` | `(*os.File, 0x1234...)` | `*os.File` |
| `&r` | `*io.Reader` | `(*io.Reader, &r)` | pointer to interface → `.Elem()` = `io.Reader` |

The "interface type" (`io.Reader`) exists **only in the static type of your variable**. At runtime, `r` *is* the pair `(*os.File, 0x1234...)`. Assigning it to `any` copies that pair — there's no inner box to preserve.

This is why `ValueOf(&r).Elem()` works: `&r` is a pointer to the *interface variable itself*. When passed to `any`, you get an `interface{}` containing `*io.Reader` (a pointer-to-interface). `.Elem()` dereferences to the interface value, which now has `Kind() == Interface` and `Type() == io.Reader`.

### `reflect.ValueOf(&s)` is a pointer to the interface variable

```go
var s any = "hello"
vp := reflect.ValueOf(&s)
// vp.Type() == *any  (pointer to interface)
// vp.Kind() == reflect.Ptr
```

| Expression | Kind | What it points to |
|------------|------|-------------------|
| `reflect.ValueOf(&s)` | `Ptr` | The interface variable `s` itself |
| `reflect.ValueOf(&s).Elem()` | `Interface` | The interface value (type slot + value slot) |
| `reflect.ValueOf(&s).Elem().Elem()` | `String` | The concrete `"hello"` |

So `reflect.ValueOf(&s)` is one level **above** the interface — it's a pointer to the variable. You need `.Elem()` to dereference that pointer and get the interface.

## Gotchas

> **Note:** The typed vs untyped nil distinction is covered in depth in [Lesson 2](../02-nil-pitfalls/README.md). This section focuses on the interface-specific reflection behavior.

### The untyped nil ("truly nil") interface vs typed nil

These are **not** the same:

```go
var a any = nil                         // untyped nil ("truly nil") interface
var b Reader = (*StringReader)(nil)     // typed nil interface

reflect.TypeOf(a)             // nil
reflect.TypeOf(b)             // *main.StringReader — the concrete type!
reflect.ValueOf(a).IsValid()  // false
reflect.ValueOf(b).IsValid()  // true (Kind ptr, IsNil() == true)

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
