# Lesson 16: Nil Types and Error Interfaces

**Run:** `make run-16-nil-and-errors`

## What you'll learn

- How `reflect.Type` and `reflect.Value` represent any Go value
- Why typed `nil` is not equal to `nil`, and how `reflect` handles both cases safely
- How typed `nil` leaks through the `error` interface
- How `errors.Is`, `errors.As`, `errors.Join`, and `errors.AsType` treat typed `nil`
- Guarding custom `Is(target error)` / `As(target any)` methods against `nil` receivers
- When generics can replace reflection (pointers) and when they can't (`any`)

## How reflection sees values

```mermaid
flowchart TB
    A["Concrete Go Value<br/>e.g., var x int = 42"]
    B["Boxed into<br/>interface{} / any"]
    C["reflect.ValueOf(x)"]
    D["reflect.Type<br/>The Blueprint"]
    E["reflect.Value<br/>The Handle"]

    A -->|boxed| B
    B --> C
    C --> D & E

    D --> D1["Kind()"]
    D --> D2["Name()"]
    D --> D3["NumField()"]

    E --> E1["Int(), String"]
    E --> E2["Field(i)"]
    E --> E3["CanSet()"]

    classDef default fill:#f9f9f9,stroke:#333,stroke-width:2px
    classDef box fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    class A,B,C box
    classDef typebox fill:#fff3e0,stroke:#e65100,stroke-width:2px
    class D typebox
    classDef valuebox fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    class E valuebox
```

- **Boxing into `any`:** `reflect.ValueOf(x)` first converts `x` into an empty interface, capturing both its type metadata and its data.
- **`reflect.Type` (The Blueprint):** describes the static shape — kind, named type, struct fields, methods.
- **`reflect.Value` (The Handle):** holds the runtime data, with methods like `.Int()`, `.Index(i)`, `.CanSet()`, and `.Elem()`.

## Typed vs untyped nil

An interface holds **both a type and a value**. An interface holding a `nil` pointer is therefore **not equal to `nil`**.

```mermaid
flowchart TB
    subgraph Untyped["1. UNTYPED NIL: var i any = nil"]
        UI["interface i"]
        UT["Type: nil"]
        UV["Value: nil"]
        URC["i == nil → true"]
        UI --> UT & UV
        UI -.-> URC
    end

    subgraph Typed["2. TYPED NIL: var p *int = nil, var i any = p"]
        TI["interface i"]
        TT["Type: *int"]
        TV["Value: nil"]
        TRC["i == nil → false!"]
        TI --> TT & TV
        TI -.-> TRC
    end

    classDef default fill:#f9f9f9,stroke:#333,stroke-width:2px
    classDef untyped fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    class UI,UT,UV,URC untyped
    classDef typed fill:#fff3e0,stroke:#e65100,stroke-width:2px
    class TI,TT,TV,TRC typed
    classDef result fill:#ffebee,stroke:#b71c1c,stroke-width:2px
    class URC,TRC result
```

Because `reflect.ValueOf(x)` boxes `x` into an `any` first, the two cases behave very differently:

| Scenario | `v := reflect.ValueOf(x)` | `v.IsValid()` | `v.IsNil()` |
| --- | --- | --- | --- |
| **Untyped `nil`** (`x = nil`) | Invalid zero `reflect.Value` | `false` | **Panics!** |
| **Typed `nil`** (`var p *int = nil; x = p`) | Valid `reflect.Value` of kind `reflect.Ptr` | `true` | `true` |

- `v.IsNil()` panics on an invalid `reflect.Value` because there is no type information to tell whether the value can even be nil.
- **Safe pattern:** always check `v.IsValid()` first, then only call `v.IsNil()` when `v.Kind()` is one of `Chan`, `Func`, `Interface`, `Map`, `Ptr`, or `Slice`. See `IsTrulyNil` in `main.go`.

## Custom error types

Returning a typed `nil` pointer as `error` boxes the pointer type into the interface:

```go
func broken() error {
    var err *MyError = nil
    return err // error{Type: *MyError, Value: nil} — err != nil is TRUE!
}
```

**Fix:** declare local error variables as `error` (`var err error`), or return an explicit `nil` on the success path.

## errors.Is and errors.As

- `errors.Is(err, target)` checks `err == nil || target == nil` first; otherwise it compares `err == target`. A typed `nil` matches `(*MyError)(nil)` but **not** untyped `nil`.
- `errors.As(err, &target)` uses reflection to check assignability. A typed `nil` `*MyError` matches and sets `extracted = nil`, returning `true` — then reading `extracted.Code` panics.

## Generics vs reflection

- **Pointer generics:** `func IsNilPtr[T any](p *T) bool { return p == nil }` is type-safe and needs no reflection.
- **Arbitrary `any`:** slices, maps, and funcs are not `comparable`, and Go has no "nil-able" constraint covering all of them. Use reflection (`IsTrulyNil`) for unknown interface values.

## Custom `Is(target error) bool`

Custom `Is` defines equality by category (e.g. status code) instead of pointer identity. Always guard the receiver first:

```go
func (e *APIError) Is(target error) bool {
    if e == nil {
        return target == nil
    }
    // compare against target...
}
```

`errors.Is` unwraps the chain automatically, calling `Is` on each layer; no manual `errors.Unwrap` needed.

## Custom `As(target any) bool`

`errors.As` checks direct assignability before calling custom `As(target)`, so `As` only handles conversions to *other* types. Since callers pass `&target` (a `**T`), `target` inside `As` is a pointer-to-pointer.

Returning `false` when `e == nil` prevents extracting a typed `nil` as another error type.

## errors.Join

- Discards untyped `nil` arguments; returns clean `nil` if all inputs are `nil`.
- Returns a `*joinError` implementing `Unwrap() []error`; `errors.Is` and `errors.As` traverse it depth-first.
- **Typed `nil` gotcha:** a typed `nil` passes the `if err != nil` filter, so `errors.Join(nil, typedNil) != nil`. Ensure `Error()` is nil-receiver-safe.

## errors.AsType\[E\]

`errors.AsType[E error](err error) (E, bool)` is a generic, type-safe replacement for `errors.As`:

- Uses direct type assertions instead of reflection — faster, no pre-declared target variable, tighter scoping.
- Compile-time checks prevent invalid targets that would panic at runtime with `errors.As`.
- Still falls back to custom `As(any) bool` methods.
- **Typed-`nil` caveat still applies:** a typed `nil` in the tree still yields `(nil, true)`.

## Interface type parameters

`errors.AsType[E]` also accepts interface types (including inline anonymous interfaces), performing a behavioral type assertion:

- The interface **must embed `error`** to satisfy `[E error]`.
- Matches any error in the chain implementing the required methods, decoupling callers from concrete types.
- No double-pointer indirection needed — pass the interface type directly instead of `&target`.

## Key Takeaways

- **Guard `nil` receivers first:** pointer-receiver methods (`Error()`, `Is()`, `As()`) can be called on a `nil` pointer. Without `if e == nil`, reading fields panics when a typed `nil` reaches `errors.Is`/`errors.As`.
- **Never return a typed `nil` as `error`:** return `nil` explicitly, or declare the variable as the `error` interface (`var err error`) so the type slot stays empty.
- **Safe reflection order:** `v.IsValid()` first, then check `v.Kind()` is nil-able, and only then call `v.IsNil()`.
- **`errors.Is` unwraps automatically:** custom `Is` methods don't need to call `errors.Unwrap`. Match by category (e.g. status code), not pointer identity.
- **Custom `As` receives a pointer-to-pointer (`**T`):** standard assignability is checked before `As` runs, so only handle conversions to *other* types inside it.
- **`errors.Join` filters untyped `nil` only:** typed `nil` survives the `err != nil` check and produces a non-nil joined error. Joined errors form a tree (`Unwrap() []error`) traversed depth-first.
- **`errors.AsType[E]` is the modern replacement for `errors.As`:** reflection-free, compile-time type-safe, still falls back to custom `As` methods. The typed-`nil` caveat still yields `(nil, true)`.
- **Interface type parameters must embed `error`** and need no double-pointer indirection.
- **Generics for concrete pointers, reflection for unknown `any`:** `func IsNilPtr[T any](p *T) bool` needs no reflection, but there is no generic constraint covering all nil-able types.
