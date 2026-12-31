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

```mermaid
flowchart LR
    subgraph IFACE["interface value (2 words)"]
        TS["Type slot\n(*_type)"]
        VS["Value slot\n(unsafe.Pointer)"]
    end
```

| Scenario | Type slot | Value slot | `i == nil` |
|----------|-----------|------------|------------|
| `var i any = nil` | `nil` | `nil` | **true** |
| `var r Reader = (*StringReader)(nil)` | `*StringReader` | `nil` | **false** |
| `var s any = "hello"` | `string` | `"hello"` | **false** |
| `var r Reader = &StringReader{...}` | `*StringReader` | ptr to struct | **false** |

**`i == nil` is true only when BOTH slots are nil.** A typed nil has a populated type slot — it's not nil.

This model explains everything:
- `reflect.ValueOf(x)` where `x` is an interface variable → unwraps, you see the **value slot** content
- `reflect.ValueOf(&x).Elem()` → gives a `reflect.Value` of `Kind == Interface` (the interface itself, both slots)

```go
var x io.Reader = os.Stdin
v := reflect.ValueOf(&x).Elem()   // v.Kind() == Interface — v is the interface value (both slots)

v.IsNil()        // checks if TYPE SLOT is nil (false here — type is *os.File)
v.Elem().IsNil() // checks if VALUE SLOT is nil (false here — value is valid pointer)
```

- `.IsNil()` on that interface `Value` → checks if **type slot** is nil
- `.Elem().IsNil()` on that interface `Value` → checks if **value slot** is nil (for pointers)

## `reflect.ValueOf` unwraps to the concrete value

```go
var s any = "hello"
v := reflect.ValueOf(s)
v.Kind() // reflect.String, NOT reflect.Interface
```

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

## Why you can't get `Kind == Interface` directly from `ValueOf`

```go
var s any = "hello"
v := reflect.ValueOf(s)
v.Kind()  // reflect.String  ← NOT reflect.Interface!
```

**The reason:** `reflect.ValueOf(x)` takes an `any` parameter. When you pass an interface variable to a function, Go assigns it to the parameter — and **assignment to an interface copies the (type, value) pair**. It never "boxes an interface inside an interface."

| Your expression | Static type | What gets passed to `any` | `ValueOf` sees |
|-----------------|-------------|---------------------------|----------------|
| `r` | `io.Reader` | `(*os.File, 0x1234...)` | `*os.File` |
| `&r` | `*io.Reader` | `(*io.Reader, &r)` | pointer to interface → `.Elem()` = `io.Reader` |

The "interface type" (`io.Reader`) exists **only in the static type of your variable**. At runtime, `r` *is* the pair `(*os.File, 0x1234...)`. Assigning it to `any` copies that pair — there's no inner box to preserve.

This is why `ValueOf(&r).Elem()` works: `&r` is a pointer to the *interface variable itself*. When passed to `any`, you get an `interface{}` containing `*io.Reader` (a pointer-to-interface). `.Elem()` dereferences to the interface value, which now has `Kind() == Interface` and `Type() == io.Reader`.

## How to get a `reflect.Value` with `Kind == Interface`

Take the address of the interface variable first:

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

### Three levels of dereference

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

**Rule:** `reflect.ValueOf(&x).Elem()` yields `Kind == Interface` iff `x` is an interface-typed variable.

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

## Gotchas

> **Note:** The typed vs untyped nil distinction is covered in depth in [Lesson 2](../02-nil-pitfalls/README.md). This section focuses on the **interface-specific reflection behavior** when you have a `reflect.Value` of `Kind == Interface`.

### Interface Value from a typed nil

When you have an interface `Value` from `ValueOf(&typedNil).Elem()`:

```go
var b Reader = (*StringReader)(nil)     // typed nil interface
v := reflect.ValueOf(&b).Elem()         // Kind == Interface

v.IsNil()        // false — the interface holds a type (type slot is populated)
v.Elem().IsNil() // true  — the contained pointer is nil (value slot is nil)
```

This is different from Lesson 2's cases because `v` here is a **reflect.Value representing the interface itself** (both slots), not the concrete value unwrapped by `ValueOf`.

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