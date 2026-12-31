# Go Reflection Tutorial

A step-by-step, hands-on tutorial covering **every aspect** of Go's `reflect` package.

## Structure

Each lesson is a standalone Go package under `lessons/`. Run any lesson with:

```bash
make run-01-foundations
make run-02-nil-pitfalls
make run-03-inspecting-types
# ... etc
```

## Lessons

| # | Lesson | What you'll learn |
|---|--------|-------------------|
| 1 | [Foundations](./lessons/01-foundations) | `reflect.TypeOf`, `reflect.ValueOf`, `Kind` vs `Type` |
| 2 | [Nil Interface Pitfalls](./lessons/02-nil-pitfalls) | `.Kind()` on nil type, typed nil trap, `.IsNil()` panics, safe `isNil` helper |
| 3 | [Inspecting Types](./lessons/03-inspecting-types) | The `reflect.Type` interface, composite kinds, method sets |
| 4 | [Inspecting Values](./lessons/04-inspecting-values) | The `reflect.Value` interface, `Interface()`, `TypeAssert`, zero values, nil checks |
| 5 | [Structs Deep Dive](./lessons/05-structs) | Fields, tags, embedded fields, method lookup |
| 6 | [Settability & Addressability](./lessons/06-settability) | The #1 reflection confusion: when can you modify a value? |
| 7 | [Slices, Arrays & Maps](./lessons/07-slices-arrays-maps) | Creating, indexing, appending, map keys and deletion |
| 8 | [Pointers](./lessons/08-pointers) | `reflect.New`, `Elem()`, nil pointers |
| 9 | [Functions & Methods](./lessons/09-functions-methods) | Dynamic invocation, `Call`, variadic, `MakeFunc` |
| 10 | [Interfaces](./lessons/10-interfaces) | Unwrapping interfaces, type assertions via reflection |
| 11 | [Channels](./lessons/11-channels) | `MakeChan`, `Select`, send/receive reflection |
| 12 | [Creating Types at Runtime](./lessons/12-creating-types) | `StructOf`, `SliceOf`, `MapOf`, `FuncOf`, `PointerTo` |
| 13 | [The Three Laws of Reflection](./lessons/13-laws) | The mental model that makes everything click |
| 14 | [Performance & Best Practices](./lessons/14-best-practices) | When to use reflection, when to avoid it, `unsafe` |
| 15 | [Real-World Examples](./lessons/15-real-world) | Tag-based marshaling, dynamic method calls, generic sort |

## The Three Laws (preview)

If you remember nothing else, remember these three laws from the official Go blog:

1. Reflection goes from **interface value** → **reflection object** → **interface value**.
2. To modify a reflection object, the value must be **settable**.
3. To modify a struct field, the field must be **exported** AND its parent must be settable.

Lesson 13 covers these in depth with visual examples.

## Running the examples

```bash
# Run a single lesson by folder name
make run-01-foundations
make run-02-nil-pitfalls
make run-15-real-world

# Run all 15 lessons in order
make run-all

# Other Makefile targets
make test              # run go test across all lessons (assertion tests included)
make vet               # run go vet
make fmt               # format all Go files
```

Several lessons include `_test.go` files with assertions for the reflection
behavior described in their READMEs. Lesson 14 also includes `testing.B`
benchmarks (`go test -bench=. ./lessons/14-best-practices`).


## Prerequisites

- Basic Go knowledge (structs, interfaces, pointers, slices, maps)
- Go 1.21+ installed

---

## `reflect.ValueOf` Gotchas — Mental Model & Edge Cases

### Mental Model

> **`reflect.ValueOf(x)` is the universal "box" that crosses normal Go values into the reflection world.**

It captures both the value and its type metadata so reflection functions can work with it.

```go
// Normal Go → Reflection
v := reflect.ValueOf(42)         // int
v := reflect.ValueOf("hello")    // string
v := reflect.ValueOf([]int{1,2}) // []int
```

### Gotcha 1: Typed and untyped `nil`

See [Lesson 2: Nil Interface Pitfalls](./lessons/02-nil-pitfalls) for an in-depth discussion.

### Gotcha 2: Modifying Variables Requires Pointers

See [Lesson 6: Settability & Addressability](./lessons/06-settability).

`reflect.ValueOf(x)` makes a **copy** of `x`. To modify the original, pass a pointer and call `.Elem()`.

```go
x := 10
v := reflect.ValueOf(&x).Elem() // Box pointer, then dereference
v.SetInt(20)                    // x is now 20
```

### Gotcha 3: Interfaces Get Unpacked

See [Lesson 10: Interfaces](./lessons/10-interfaces).

`reflect.ValueOf(interfaceVar)` boxes the **concrete underlying type**, not the interface type itself.

```go
var r io.Reader = os.Stdin
v := reflect.ValueOf(r) // Type is *os.File, not io.Reader

// To preserve interface type, pass a pointer and dereference:
v := reflect.ValueOf(&r).Elem() // Type is io.Reader
```

---

Enjoy!
