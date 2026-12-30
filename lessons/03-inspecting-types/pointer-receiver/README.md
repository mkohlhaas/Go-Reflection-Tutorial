# Value vs Pointer Receivers: A One-Character Change with a Wide Blast Radius

Changing a method receiver from

```go
func (p Person) Birthday() { p.Age++ }
```

to

```go
func (p *Person) Birthday() { p.Age++ }
```

is a one-character change (`p` → `p *Person`), but its effects go far beyond mutation.

## Core rule

- **Value receiver** `func (T) M()` → `M` belongs to both `T` and `*T`.
- **Pointer receiver** `func (*T) M()` → `M` belongs only to `*T`.

Everything below follows from this rule.

## When to use this

Check method sets and receiver choices when:

- Designing a type's API and deciding between value and pointer receivers
- Verifying interface satisfaction at compile time or with `reflect.Type.Implements`
- Debugging why a method is missing from a value's method set or reflection lookup

```go
type Greeter interface{ Greet() string }
type Person struct{ Name string }

func (p *Person) Greet() string { return "Hi, " + p.Name }

var _ Greeter = (*Person)(nil) // *Person implements Greeter
// var _ Greeter = Person{}    // compile error: Greet is not in Person's method set
```

## Keep receiver types consistent

Go's style guidance is to avoid mixing value and pointer receivers on the same type: choose **all value receivers** or **all pointer receivers**. If any method needs to mutate the value, use pointer receivers for the whole type.

- Lesson 3's main example uses an all-value-receiver `Person` (`Greet`, `Birthday`).
- This extra example uses an all-pointer-receiver `Person` (`Greet`, `Birthday`), so `Person` has no methods and `*Person` has both.

## What changes

| Area | Value receiver | Pointer receiver |
|------|----------------|------------------|
| Method set of `T` | Includes `M` | Does **not** include `M` |
| Method set of `*T` | Includes `M` | Includes `M` |
| `reflect.TypeFor[T]().NumMethod()` | Counts `M` | Does not count `M` |
| `reflect.TypeFor[T]().MethodByName("M")` | Found | Not found |
| `reflect.TypeFor[*T]().MethodByName("M")` | Found | Found |
| Interface satisfaction | `T` and `*T` implement it | Only `*T` implements it |
| Mutation | Modifies a copy | Modifies the original |
| Embedded in struct `S` | Promoted to `S` and `*S` | Promoted only to `*S` |

## Why it surprises people

A direct call such as `p.Birthday()` still compiles after switching to a pointer receiver whenever `p` is addressable: Go implicitly rewrites it to `(&p).Birthday()`.

Reflection, interfaces, and method-set checks do **not** perform that implicit address-taking. They see method sets exactly as defined by the core rule, so the change appears in:

- `NumMethod()` and `Type.Methods()` output
- `MethodByName()` lookups
- `Implements()` checks
- promoted methods on embedded structs
- code handling interface values or non-addressable values

## See it in action

The runnable example in this directory demonstrates:

- `Person` has no methods; `*Person` has `Greet` and `Birthday`
- `Employee` embeds `Person` by value and promotes only `Work`, while `*Employee` also promotes `Greet` and `Birthday`
- `Birthday()` mutates the original `p.Age` (`30` → `31`)

Run it with:

```sh
make run-03-pointer-receiver
```
