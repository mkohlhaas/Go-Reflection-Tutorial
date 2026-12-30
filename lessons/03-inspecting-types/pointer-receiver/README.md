# Value vs Pointer Receivers: A Small Change with a Wide Blast Radius

Changing a method receiver from

```go
func (p Person) Birthday() { p.Age++ }
```

to

```go
func (p *Person) Birthday() { p.Age++ }
```

is a one-character change (`p` → `p *Person`), but it affects much more than
mutation behavior.

## Core rule

- **Value receiver** `func (T) M()` → `M` belongs to both `T` and `*T`.
- **Pointer receiver** `func (*T) M()` → `M` belongs only to `*T`.

Everything below follows from this rule.

## Keep receiver types consistent

Go's style guidance is to avoid mixing value and pointer receivers on the same
type: pick **all value receivers** or **all pointer receivers**. If any method
needs to mutate the value, use pointer receivers for the whole type.

- Lesson 3's main example uses an all-value-receiver `Person` (`Greet`,
  `Birthday`).
- This extra example uses an all-pointer-receiver `Person` (`Greet`, `Birthday`,
  `SetAge`), so `Person` has no methods in its method set and `*Person` has all
  three.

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
| Embedded in another struct `S` | Promoted to `S` and `*S` | Promoted only to `*S` |

## Why it surprises people

A direct call such as `p.Birthday()` still compiles after switching to a pointer
receiver whenever `p` is addressable: Go automatically rewrites it to
`(&p).Birthday()`.

Reflection, interfaces, and method-set checks do **not** perform that implicit
address-taking. They see the method sets exactly as defined by the core rule.
That is why the change can look harmless in normal calls but show up in:

- `NumMethod()` and `Method(i)` output
- `MethodByName()` lookups
- `Implements()` checks
- promoted methods on embedded structs
- code that works with interface values or non-addressable values

## See it in action

The runnable example in this directory demonstrates:

- `Person` has no methods; `*Person` has `Greet`, `Birthday`, and `SetAge`
- `Person` does not implement `Ager`; `*Person` does
- `Employee` embeds `Person` by value and promotes only its own `Work` method,
  while `*Employee` promotes all three pointer-receiver methods too
- `Birthday()` and `SetAge()` mutate the original `p.Age`

Run it with:

```sh
make run-03-pointer-receiver
```
