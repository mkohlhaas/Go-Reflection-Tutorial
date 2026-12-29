# Lesson 9: Interfaces

**Run:** `make run-09-interfaces`

## What you'll learn

- Unwrapping an interface: `reflect.ValueOf(&iface).Elem()` gives a `reflect.Value` whose `Kind` is `Interface`
- `reflect.ValueOf` always unwraps one layer of interface — you cannot get `Kind == Interface` from `reflect.ValueOf(x)` directly
- `reflect.TypeOf` returns the concrete type behind an interface
- Nil interface edge cases:
  - A truly nil `any` → `reflect.ValueOf` returns an invalid `Value`
  - A typed nil pointer in an interface → `reflect.TypeOf` returns `nil` (the interface itself is nil)
  - Use `reflect.ValueOf(&typedNil).Elem()` to inspect it safely
- Type assertions via reflection: `v.Interface().(T)`
- `Implements()` — checking if a type satisfies an interface
- Calling methods on interface values via reflection

## Key takeaway

Interfaces are the trickiest part of reflection. Remember: `reflect.ValueOf` unwraps one interface layer, and a typed-nil interface (`var r Reader = nil`) is not the same as a plain nil `any`.

## Gotchas — read carefully

### The nil interface vs typed nil

These are **not** the same:

```go
var a any = nil                         // plain nil interface
var b Reader = (*StringReader)(nil)     // typed nil interface

reflect.TypeOf(a)   // nil
reflect.TypeOf(b)   // *main.StringReader — the concrete type!
reflect.ValueOf(b).IsValid() // false — reflect.ValueOf sees a nil interface
```

To safely inspect a possibly-typed-nil interface, take its address:

```go
v := reflect.ValueOf(&b).Elem() // Kind == Interface, IsNil() == true
```

### `reflect.ValueOf` unwraps

```go
var s any = "hello"
v := reflect.ValueOf(s)
v.Kind() // reflect.String, NOT reflect.Interface
```

If you need the interface `Kind`, box it in another layer or use `reflect.ValueOf(&s).Elem()`.

### Pointer-receiver methods

```go
type Reader interface { Read([]byte) (int, error) }
type StringReader struct{ data string }
func (r *StringReader) Read(p []byte) (int, error) { ... }

var sr StringReader{}
reflect.TypeOf(sr).Implements(reflect.TypeOf((*Reader)(nil)).Elem()) // false — method is on *StringReader
reflect.TypeOf(&sr).Implements(...)                                    // true
```

## Example

```go
var s any = "hello"
vs := reflect.ValueOf(&s).Elem() // Kind == Interface
vs.Elem().String()               // "hello"
```
