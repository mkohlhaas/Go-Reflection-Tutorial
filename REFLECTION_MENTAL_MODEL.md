# Go Reflection Mental Model: Interfaces, Slots, and `any` Conversion

This document explains the core mental model for understanding Go's reflection system, particularly around interfaces and the `reflect.ValueOf`/`reflect.TypeOf` functions.

---

## 1. The Interface Slot Model

**Every interface value in Go is two words (two pointers):**

```
┌─────────────────────────────────────┐
│ interface value (2 words)           │
├──────────────────┬──────────────────┤
│ Type slot        │ Value slot       │
│ (*_type)         │ (unsafe.Pointer) │
└──────────────────┴──────────────────┘
```

This is true for **all** interfaces: `any`, `interface{}`, `Reader`, `error`, etc.

### Slot Contents by Scenario

| Scenario | Type slot | Value slot | `i == nil` |
|----------|-----------|------------|------------|
| `var i any = nil` | `nil` | `nil` | **true** |
| `var r Reader = (*StringReader)(nil)` | `*StringReader` | `nil` | **false** |
| `var s any = "hello"` | `string` | `"hello"` | **false** |
| `var r Reader = &StringReader{...}` | `*StringReader` | ptr to struct | **false** |

**Rule:** `i == nil` is true **only when BOTH slots are nil**. A typed nil has a populated type slot — it's not nil.

---

## 2. The `any` Conversion (Implicit at Call Site)

Any function taking `any` (or `interface{}`) triggers an implicit conversion:

```go
func ValueOf(x any) Value  // parameter type is `any`

// When you call:
reflect.ValueOf(42)

// This happens FIRST at the call site:
var anyVal any = 42  // 42 converted to interface: type=int, value=42

// THEN ValueOf receives `anyVal`
```

This is **not specific to reflection** — it happens for any function taking `any`:

```go
func Print(x any) { ... }
Print(42)           // int → any (type=int, value=42)
Print("hello")      // string → any
json.Marshal(map[string]int{"a": 1})  // map → any
```

---

## 3. What `reflect.ValueOf` Returns

`ValueOf` receives an `any` and **unwraps one interface layer** if present:

| You pass | `any` slots at call site | `ValueOf` returns |
|----------|--------------------------|-------------------|
| `42` | type=`int`, value=`42` | `Kind=Int` (value slot) |
| `"hello"` | type=`string`, value=`"hello"` | `Kind=String` |
| `&s` (`*string`) | type=`*string`, value=ptr | `Kind=Ptr` |
| `var i any = "hi"` | type=`string`, value=`"hi"` | `Kind=String` (unwrapped!) |
| `&i` (`*any`) | type=`*any`, value=ptr to interface | `Kind=Ptr` → `.Elem()` = `Kind=Interface` |

### Key Rule

- **Concrete type passed** → `ValueOf` gives you the concrete value (value slot)
- **Interface type passed** → `ValueOf` **unwraps one layer**, gives you what's *inside* the value slot
- **Pointer to interface passed** → `ValueOf` gives you the pointer; `.Elem()` gives you the **interface itself** (both slots visible)

---

## 4. Getting the Interface Itself (Kind == Interface)

To observe the interface slots via reflection, you must take the **address of the interface variable**:

```go
var s any = "hello"

// ❌ This unwraps to the concrete value:
v := reflect.ValueOf(s)        // Kind = String

// ✅ This gives you the interface itself:
v := reflect.ValueOf(&s).Elem() // Kind = Interface
```

| Step | Expression | Kind |
|------|------------|------|
| 1 | `&s` | `*any` (pointer to interface variable) |
| 2 | `reflect.ValueOf(&s)` | `Ptr` (points to interface) |
| 3 | `.Elem()` | `Interface` (the interface value itself — both slots!) |

Now you can inspect both slots:
- `v.IsNil()` → checks if **type slot** is nil
- `v.Elem()` → gets the **value slot** content
- `v.Elem().IsNil()` → checks if value slot is nil (for pointers)

---

## 5. Nil Interface vs Typed Nil

### Untyped Nil ("Truly Nil")
```go
var a any = nil
reflect.TypeOf(a)             // nil
reflect.ValueOf(a).IsValid()  // false (no concrete value)
```

Interface slots: type=`nil`, value=`nil`

### Typed Nil
```go
var nilPtr *StringReader = nil
var b Reader = nilPtr
reflect.TypeOf(b)             // *StringReader — the concrete type!
reflect.ValueOf(b).IsValid()  // true (Kind=Ptr, IsNil()=true)
```

Interface slots: type=`*StringReader`, value=`nil`

**Key difference:** `b == nil` is `false` because the type slot is populated.

### Inspecting Typed Nil via Reflection
```go
vBox := reflect.ValueOf(&b).Elem()  // Kind=Interface
vBox.IsNil()                        // false — interface holds a type (type slot populated)
vBox.Elem().IsNil()                 // true  — contained pointer is nil (value slot nil)
```

---

## 6. Reflection Entry Points

`ValueOf`/`TypeOf` are for **inspecting existing values**. Other entry points create values:

| Function | Purpose |
|----------|---------|
| `reflect.ValueOf(x)` | `Value` from existing value |
| `reflect.TypeOf(x)` | `Type` from existing value |
| `reflect.TypeFor[T]()` | `Type` from type parameter (Go 1.18+) |
| `reflect.New(t)` | `Value` — pointer to zero value of type `t` |
| `reflect.Zero(t)` | `Value` — zero value of type `t` |
| `reflect.MakeSlice(t, n, cap)` | `Value` — new slice |
| `reflect.MakeMap(t)` | `Value` — new map |
| `reflect.MakeChan(t, buffer)` | `Value` — new channel |
| `reflect.MakeFunc(t, fn)` | `Value` — new function |

---

## 7. Summary: The Complete Flow

```
Your Go value (any type)
        │
        ▼
┌────────────────────────┐
│ Implicit `any` conversion │  (at call site)
│ type slot + value slot     │
└────────────────────────┘
        │
        ▼
    reflect.ValueOf(x)
        │
        ├─ Concrete type in `any` ──► Returns value slot (Kind = concrete type)
        │
        ├─ Interface in `any` ──────► Unwraps ONE layer, returns value slot
        │
        └─ Pointer to interface ───► Returns Ptr; .Elem() = Interface (both slots)
```

---

## 8. Common Gotchas

1. **`ValueOf(interface)` never returns `Kind=Interface`** — it unwraps
2. **Typed nil ≠ untyped nil** — `var r Reader = (*R)(nil)` makes `r == nil` false
3. **`v.IsNil()` panics on non-nillable kinds** — check `v.Kind()` first
4. **`v.Kind()` panics on invalid `Value`** — check `v.IsValid()` first
5. **Pointer receiver methods** — `TypeFor[T]().Implements(...)` needs pointer type if methods are on pointer receiver

---

## 9. Safe Nil Check Pattern

```go
func isNil(x any) bool {
    if x == nil {           // catches untyped nil
        return true
    }
    v := reflect.ValueOf(x)
    switch v.Kind() {
    case reflect.Chan, reflect.Func, reflect.Interface, 
         reflect.Map, reflect.Pointer, reflect.Slice:
        return v.IsNil()     // catches typed nil (only safe on nillable kinds)
    }
    return false
}
```

---

This mental model — **interface = type slot + value slot**, with `any` conversion at call sites and `ValueOf` unwrapping one layer — explains all reflection behavior around interfaces.

---

## 10. Under the Hood: `reflect.Value` Implementation

### Internal Struct Definition

In the Go runtime (`src/reflect/value.go`), `reflect.Value` is a **3-word struct** (24 bytes on 64-bit):

```go
type Value struct {
	typ_ *abi.Type      // pointer to runtime type descriptor
	ptr  unsafe.Pointer // pointer to data (or data itself for non-pointer types)
	flag uintptr        // packed bitmask: Kind, addressability, read-only, indirection, method
}
```

| Field | Purpose |
|-------|---------|
| `typ_` | Points to Go's internal type descriptor (`*abi.Type`) — knows size, methods, fields, etc. |
| `ptr` | Raw pointer to the actual data in memory. For pointer-backed kinds (maps, chans, funcs) it holds the pointer; for others it points to the value. |
| `flag` | Bitpacked metadata (see below) |

### The `flag` Bitpack

```go
const (
	flagKindWidth      = 5                 // 5 bits = 32 kinds (0-31)
	flagKindMask       = 1<<flagKindWidth - 1
	flagAddr     uintptr = 1 << 5         // addressable (CanAddr)
	flagRO       uintptr = 1 << 6         // read-only (unexported field)
	flagIndir    uintptr = 1 << 7         // indirect: ptr points to data
	flagMethod   uintptr = 1 << 8         // this Value is a bound method
	// ... other flags
)
```

- **Kind** — lowest 5 bits (`v.Kind()`)
- **Addressable** — `CanAddr()` true (flagAddr set)
- **Read-only** — `CanSet()` false (flagRO set, e.g., unexported fields)
- **Indirect** — `ptr` is a pointer *to* the data, not the data itself
- **Method** — this Value represents a bound method (`v.Method(i)`)

---

## 11. How `ValueOf` Is Actually Implemented

```go
func ValueOf(i any) Value {
	if i == nil {
		return Value{}  // zero Value: IsValid() == false
	}
	escapes(i)         // force i to heap so GC tracks the unsafe.Pointer
	return unpackEface(i)
}
```

### Step by Step

1. **Nil check** — if `i == nil` (untyped nil), return zero `Value{}` (invalid)

2. **`escapes(i)`** — tells compiler: "this interface's data must live on heap". Because `reflect.Value` stores an `unsafe.Pointer`, the GC needs to track it. Without this, stack-allocated data could be moved/invalidated.

3. **`unpackEface(i)`** — internal function that:
   - Casts the `any` (empty interface) header to `emptyInterface` struct
   - Extracts `*abi.Type` → `typ_`
   - Extracts `unsafe.Pointer` → `ptr`
   - Determines `flag` bits (Kind, indirection, etc.)
   - Returns populated `Value`

### Why This Matters

- **Heap allocation** — `ValueOf` forces the argument to escape to heap. Calling in hot paths allocates.
- **No copy of `Value`** — 3 words returned by value is cheap (no heap alloc for the `Value` itself)
- **Typed nil works** — `var p *T = nil; ValueOf(p)` passes `any` with type=`*T`, value=nil → `unpackEface` creates valid Value with `Kind=Ptr`, `IsNil()=true`

---

## 12. `reflect.Type` vs `reflect.Value`

| Aspect | `reflect.Type` | `reflect.Value` |
|--------|----------------|-----------------|
| **Purpose** | Type metadata (read-only blueprint) | Live data + type (can read/write) |
| **Fields** | `*abi.Type` only | `typ_`, `ptr`, `flag` |
| **Addressability** | N/A | `CanAddr()`, `CanSet()` |
| **Heap escape** | **No** — only reads type descriptor | **Yes** — `escapes(i)` forces data to heap |
| **Untyped nil** | Returns `nil` (panic on `.Kind()`) | Returns invalid `Value` (`.IsValid() == false`) |
| **Typed nil** | Works: `TypeOf((*T)(nil))` → `*T` | Works: valid Value, `Kind=Ptr`, `IsNil()=true` |
| **Methods** | `.Kind()`, `.Name()`, `.Field(i)`, `.Method(i)` | `.Int()`, `.SetInt()`, `.Call()`, `.Elem()`, `.Field(i)` |
| **Interface type** | `TypeOf((*Interface)(nil)).Elem()` or `TypeFor[Interface]()` | `ValueOf(&iface).Elem()` |

### Why `TypeOf` Doesn't Escape

```go
func TypeOf(i any) Type {
	if i == nil {
		return nil
	}
	return unpackEface(i).typ  // only extracts type descriptor, no data pointer kept
}
```

It discards the data pointer immediately — no `unsafe.Pointer` stored, no GC tracking needed.

---

## 13. Practical Implications

### Performance

- **`ValueOf` in hot loops** → heap allocations. Cache `reflect.Type` instead, or use `reflect.TypeFor[T]()`.
- **`TypeOf` is cheaper** — no escape, just reads type metadata.
- **`reflect.Value` by value** — passing/returning is 3 words (registers on amd64), not a heap allocation.

### Safety

- **`CanSet()` / `CanAddr()`** depend on `flagAddr` / `flagRO` — set when `ValueOf(&x)` is used, not `ValueOf(x)`.
- **Read-only flag** — unexported struct fields get `flagRO`, so `.CanSet() == false` even with pointer.
- **Indirect flag** — for interface values, `ptr` points to the interface data (which itself points to real data).

### Getting Interface Type

```go
// Old way (pre-Go 1.22)
t := reflect.TypeOf((*io.Reader)(nil)).Elem()

// Go 1.22+
t := reflect.TypeFor[io.Reader]()
```

Both give you the `reflect.Type` of the *interface* `io.Reader`, not a concrete implementation.

---

## 14. Complete Picture: From Go Value to Reflection Object

```
Your Go variable: x := 42
        │
        ▼
┌─────────────────────────────────────┐
│ Call site: implicit any conversion  │
│ anyVal = any{type=int, value=42}    │
└─────────────────────────────────────┘
        │
        ▼
┌─────────────────────────────────────┐
│ reflect.ValueOf(anyVal)             │
│   1. if anyVal == nil → Value{}     │
│   2. escapes(anyVal) → heap alloc   │
│   3. unpackEface(anyVal) →          │
│      Value{                          │
│        typ_: *abi.Type (int),        │
│        ptr: unsafe.Pointer(&42),     │
│        flag: Kind=Int | flagIndir    │
│      }                               │
└─────────────────────────────────────┘
        │
        ▼
    reflect.Value { Kind=Int, IsValid=true }
```

---

## 15. Summary: Key Takeaways

1. **`any` conversion happens at call site** — not in `ValueOf`
2. **`ValueOf` unwraps one interface layer** — you see value slot, not the interface
3. **Interface = 2 slots (type + value)** — `nil` only when both nil
4. **`ValueOf(&iface).Elem()`** — the only way to see both slots via reflection
5. **`reflect.Value` = 3 words** — `typ_`, `ptr`, `flag` (cheap to pass by value)
6. **`escapes(i)` forces heap allocation** — reflection in hot paths allocates
7. **`reflect.Type` is simpler** — read-only, no escape, no addressability
8. **Typed nil ≠ untyped nil** — type slot populated = not nil
8. **`flag` bitpack** — controls `CanSet`, `CanAddr`, `IsValid`, `Kind`, indirection

---

*This document combines the conceptual mental model with the actual Go runtime implementation details.*