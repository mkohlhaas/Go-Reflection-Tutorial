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