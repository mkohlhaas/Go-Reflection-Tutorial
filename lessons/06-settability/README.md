# Lesson 6: Settability & Addressability

**Run:** `make run-06-settability`

## What you'll learn

- **Settability**: `CanSet()` reports whether a `reflect.Value` can be modified
- **Addressability**: a value is addressable if you can take its address (`&x`)
- **The golden rule**: to modify a value, pass a pointer — `reflect.ValueOf(&x).Elem()`
- **Common pitfall**: value receivers work on copies, not the original
- Settable values must be addressable; map elements are neither addressable nor settable — use `SetMapIndex` to mutate maps
- `SetX` methods: `SetInt`, `SetString`, `SetBool`, `SetFloat`, `SetBytes`, generic `Set()`
- The settability chain: every step to a nested field must be settable
- `CanAddr()` — whether you can take the address of a value

## Key takeaway

Settability is the #1 reflection confusion. `reflect.ValueOf(x)` gives you an **unsettable** copy. To modify `x`, you must use `reflect.ValueOf(&x).Elem()` to get a settable reference to the original storage.

## When to use this

Settability matters whenever reflection needs to write back:

- Applying configuration or request data to an existing struct through a pointer
- Generic field setters and validators that update exported fields
- Debugging panics from `Set*` on copies, unexported fields, or map elements

```go
type Settings struct{ Timeout int }

s := Settings{Timeout: 5}
v := reflect.ValueOf(&s).Elem()
v.FieldByName("Timeout").SetInt(30) // s.Timeout == 30
```

## The memory model

Think of a `reflect.Value` as a handle to storage:

| How you obtained it | Addressable? | Settable? | Example |
|---------------------|-------------|-----------|---------|
| `reflect.ValueOf(x)` | ❌ | ❌ | A copy — you can't write back to `x` |
| `reflect.ValueOf(&x).Elem()` | ✅ | ✅ | A pointer dereference — you can write back |
| `reflect.ValueOf(&s).Elem().Field(i)` | ✅ | ✅ | A struct field via pointer |
| `reflect.ValueOf(s).Field(i)` | ❌ | ❌ | A struct field via value copy |
| Slice element `v.Index(i)` | ✅ | ✅ | Backed by the slice's array |
| Map element `v.MapIndex(k)` | ❌ | ❌ | Neither addressable nor settable — mutate with `SetMapIndex` |

## Wrong vs right

**Wrong** — this panics:

```go
n := 42
v := reflect.ValueOf(n)
v.SetInt(100) // PANIC: not settable
```

**Right**:

```go
n := 42
v := reflect.ValueOf(&n).Elem()
v.SetInt(100) // OK, n is now 100
```

## Settability chain

To set a nested field, **every step in the chain must be settable**:

```go
// OK — pointer to outer makes everything downstream settable
reflect.ValueOf(&outer).Elem().Field("Inner").Field("Host").SetString("x")

// NOT OK — value copy breaks the chain at the first field
reflect.ValueOf(outer).Field("Inner").Field("Host").SetString("x") // PANIC
```
