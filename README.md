# Go Reflection Tutorial

A step-by-step, hands-on tutorial covering **every aspect** of Go's `reflect` package.

## Structure

Each lesson is a standalone Go package under `lessons/`. Run any lesson with:

```bash
make run-01-foundations
make run-02-inspecting-types
make run-03-inspecting-values
# ... etc
```

## Lessons

| # | Lesson | What you'll learn |
|---|--------|-------------------|
| 1 | [Foundations](./lessons/01-foundations) | `reflect.TypeOf`, `reflect.ValueOf`, `Kind` vs `Type` |
| 2 | [Inspecting Types](./lessons/02-inspecting-types) | The `reflect.Type` interface, composite kinds, method sets |
| 3 | [Inspecting Values](./lessons/03-inspecting-values) | The `reflect.Value` interface, `Interface()`, zero values, nil checks |
| 4 | [Structs Deep Dive](./lessons/04-structs) | Fields, tags, embedded fields, method lookup |
| 5 | [Settability & Addressability](./lessons/05-settability) | The #1 reflection confusion: when can you modify a value? |
| 6 | [Slices, Arrays & Maps](./lessons/06-slices-arrays-maps) | Creating, indexing, appending, map keys and deletion |
| 7 | [Pointers](./lessons/07-pointers) | `reflect.New`, `Elem()`, nil pointers |
| 8 | [Functions & Methods](./lessons/08-functions-methods) | Dynamic invocation, `Call`, variadic, `MakeFunc` |
| 9 | [Interfaces](./lessons/09-interfaces) | Unwrapping interfaces, type assertions via reflection |
| 10 | [Channels](./lessons/10-channels) | `MakeChan`, `Select`, send/receive reflection |
| 11 | [Creating Types at Runtime](./lessons/11-creating-types) | `StructOf`, `SliceOf`, `MapOf`, `FuncOf`, `PtrTo` |
| 12 | [The Three Laws of Reflection](./lessons/12-laws) | The mental model that makes everything click |
| 13 | [Performance & Best Practices](./lessons/13-best-practices) | When to use reflection, when to avoid it, `unsafe` |
| 14 | [Real-World Examples](./lessons/14-real-world) | Tag-based marshaling, dynamic method calls, generic sort |
| 15 | [Nil Interface Pitfalls](./lessons/15-nil-pitfalls) | `.Kind()` on nil type, typed nil trap, `.IsNil()` panics, safe `isNil` helper |

## The Three Laws (preview)

If you remember nothing else, remember these three laws from the official Go blog:

1. Reflection goes from **interface value** → **reflection object** → **interface value**.
2. To modify a reflection object, the value must be **settable**.
3. To modify a struct field, the field must be **exported** AND its parent must be settable.

Lesson 12 covers these in depth with visual examples.

## Running the examples

```bash
# Run a single lesson by folder name
make run-01-foundations
make run-05-settability
make run-14-real-world

# Run all 14 lessons in order
make run-all

# Other Makefile targets
make test              # run go test across all lessons
make vet               # run go vet
make fmt               # format all Go files
```


## Prerequisites

- Basic Go knowledge (structs, interfaces, pointers, slices, maps)
- Go 1.21+ installed

Enjoy!