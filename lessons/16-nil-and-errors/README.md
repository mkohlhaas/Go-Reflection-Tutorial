# Lesson 16: Nil Types and Error Interfaces

**Run:** `make run-16-nil-and-errors`

In Go’s `reflect` package, every value is represented as a pair of **`reflect.Type`** (what it is) and **`reflect.Value`** (the actual data), which wrap a standard Go interface (`any`).

Mermaid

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



How Reflection Sees Values

- **Boxing into `any`:** Passing a variable to `reflect.ValueOf(x)` first converts it into an empty interface (`any`), capturing both its type metadata and a pointer to its data.
- **`reflect.Type` (The Blueprint):** Describes the static shape of the value—its **Kind** (underlying category like `struct`, `slice`, or `int`), its named type, struct fields, and methods.
- **`reflect.Value` (The Handle):** Holds the runtime value itself, providing methods to read data (`.Int()`, `.Index(i)`), inspect mutability (`.CanSet()`), or modify it if passed by pointer (`.Elem()`).

## Typed vs untyped nil

In Go, the "nil problem" occurs because an interface (and a `reflect.Value`) holds **both a type and a value**, meaning an interface holding a `nil` pointer is **not equal to `nil`**.

Untyped `nil` vs. Typed `nil`

Mermaid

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



- **Untyped `nil`:** Both the type slot and the value slot are empty (`nil`). Comparing it to `nil` returns `true`.
- **Typed `nil`:** When you assign a `nil` concrete pointer (like `var p *int = nil`) to an interface, the type slot gets filled with `*int` while the value slot stays `nil`. Because the type slot is no longer empty, `i == nil` evaluates to `false`.

---

How `reflect` Handles Both

Because `reflect.ValueOf(x)` converts `x` into an `any` interface first, the two cases behave very differently in reflection:

| Scenario | `v := reflect.ValueOf(x)` | `v.IsValid()` | `v.IsNil()` |
| --- | --- | --- | --- |
| **Untyped `nil`** (`x = nil`) | Invalid zero `reflect.Value` | `false` | **Panics!** |
| **Typed `nil`** (`var p *int = nil; x = p`) | Valid `reflect.Value` of kind `reflect.Ptr` | `true` | `true` |

- **Why `v.IsNil()` panics on untyped `nil`:** An untyped `nil` has no type information at all, so `reflect` doesn't even know if it's a type that *can* be nil (like a pointer, slice, or map).
- **The Safe Reflection Check:** Always check `v.IsValid()` first, and only call `v.IsNil()` after verifying the `Kind` is nil-able (Pointer, Interface, Slice, Map, Chan, or Func).

### Code example

To safely check if *any* value is `nil` in Go using reflection—whether it is an **untyped `nil`**, a **typed `nil`**, or a **non-nilable value** like an `int`—you must guard `IsNil()` with `IsValid()` and a `Kind()` check.


```go
package main

import (
	"fmt"
	"reflect"
)

// IsTrulyNil safely checks if an interface holds an untyped nil OR a typed nil.
func IsTrulyNil(x any) bool {
	// 1. Fast path for untyped nil
	if x == nil {
		return true
	}

	v := reflect.ValueOf(x)

	// 2. Check if reflect.Value is valid (guards against untyped nil)
	if !v.IsValid() {
		return true
	}

	// 3. Only call IsNil() on kinds that support nil in Go
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil()
	}

	// Non-nilable types (int, string, struct, bool, etc.) can never be nil
	return false
}

func main() {
	var untypedNil any = nil
	var typedNil *int = nil
	var nilSlice []string = nil
	var number int = 42

	fmt.Println("Untyped nil:", IsTrulyNil(untypedNil)) // true
	fmt.Println("Typed nil:  ", IsTrulyNil(typedNil))   // true (typedNil == nil in any would be false!)
	fmt.Println("Nil slice:  ", IsTrulyNil(nilSlice))   // true
	fmt.Println("Integer 42: ", IsTrulyNil(number))     // false (does not panic!)
}
```



Why Each Guard Matters

- **`if x == nil` / `!v.IsValid()`:** Catches untyped `nil` immediately before `v.IsNil()` can panic on a zero `reflect.Value`.
- **`switch v.Kind()`:** Prevents a panic when someone passes a concrete value type like `42` or `struct{}{}`, because calling `.IsNil()` on an `int` or `struct` panics at runtime.

## Custom error types

Because `error` in Go is an **interface**, returning a `nil` pointer of a custom error type wraps it into a **typed `nil` interface**—causing `err != nil` to evaluate to `true` even when no error occurred.


```go
package main

import "fmt"

type MyError struct {
	Msg string
}

func (e *MyError) Error() string {
	return e.Msg
}

// ❌ BUG: Returns a concrete pointer (*MyError), which gets boxed into the `error` interface.
func brokenCheck(fail bool) error {
	var err *MyError = nil
	if fail {
		err = &MyError{Msg: "something failed"}
	}
	return err // When fail == false, returns error(Type: *MyError, Value: nil)
}

// ✅ FIX: Always return the `error` interface type (or an explicit untyped `nil`).
func fixedCheck(fail bool) error {
	if fail {
		return &MyError{Msg: "something failed"}
	}
	return nil // Returns error(Type: nil, Value: nil)
}

func main() {
	err1 := brokenCheck(false)
	fmt.Println("brokenCheck != nil:", err1 != nil) // true! (Trapped by typed nil)

	err2 := fixedCheck(false)
	fmt.Println("fixedCheck  != nil:", err2 != nil) // false! (Clean untyped nil)
}
```

Why This Happens

- **Interface Conversion on Return:** When `brokenCheck` returns `var err *MyError = nil` as an `error`, Go boxes `*MyError` into the interface's type slot while leaving the data slot `nil`.
- **How to Avoid It:** Declare local error variables as the `error` interface (`var err error`) rather than a concrete pointer (`var err *MyError`), or explicitly `return nil` on the success path.

## errors.Is and errors.As

Both **`errors.Is` and `errors.As` treat a typed `nil` error as a real, non-nil error**, meaning they will match the typed `nil` against its concrete type and return `true`—often leading to a `nil`\-pointer dereference panic when you access fields on the extracted error.

How `errors.Is` and `errors.As` Behave


```go
package main

import (
	"errors"
	"fmt"
)

type MyError struct {
	Code int
}

func (e *MyError) Error() string {
	return fmt.Sprintf("code: %d", e.Code)
}

func getTypedNilError() error {
	var err *MyError = nil
	return err // Returns error(Type: *MyError, Value: nil)
}

func main() {
	err := getTypedNilError()

	// 1. errors.Is compares comparable values directly (err == target)
	var targetNil *MyError = nil
	fmt.Println("errors.Is(err, (*MyError)(nil)):", errors.Is(err, targetNil)) // true!
	fmt.Println("errors.Is(err, nil):            ", errors.Is(err, nil))       // false!

	// 2. errors.As checks type assignability via reflection, even if the pointer is nil
	var extracted *MyError
	if errors.As(err, &extracted) {
		fmt.Println("errors.As matched! extracted == nil:", extracted == nil) // true!
		// fmt.Println(extracted.Code) // 💥 PANIC: runtime error: invalid memory address or nil pointer dereference
	}
}
```

What Happens Under the Hood

- **`errors.Is(err, target)`:** Checks `if err == nil || target == nil { return err == target }` first. Because `err` is a typed `nil` (`err != nil` is `true`), it skips that guard and checks `err == target`. If `target` is also `(*MyError)(nil)`, they match and return `true`; if `target` is untyped `nil`, it returns `false`.
- **`errors.As(err, &target)`:** Uses `reflect.ValueOf(err)` to inspect the concrete type stored in the interface. Since `reflect.ValueOf(err).Type()` is `*MyError` (even though `.IsNil()` is `true`), `errors.As` sets `extracted` to `nil` and returns `true`.
- **The Downstream Trap:** Because `errors.As` succeeds, callers assume `extracted` points to a valid struct and immediately read `extracted.Code` or call `extracted.Error()`, triggering a `nil`\-pointer panic.

## Generic nil check

With **Go generics**, you can write a compile-time type-safe `IsNil` check for pointers without reflection, though checking *arbitrary* interface values (`any`) still requires reflection because generics cannot constrain all nil-able types at once.

1\. Generic Pointer Check (Zero Reflection)

If you know you are dealing with pointer types (`*T`), a generic constraint (`~*T` or `comparable`) lets you compare directly against `nil` with zero runtime overhead:


```go
package main

import "fmt"

// IsNilPtr checks any pointer type *T without reflection.
func IsNilPtr[T any](p *T) bool {
	return p == nil
}

// Coalesce returns fallback if p is nil, otherwise *p.
func Coalesce[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}

func main() {
	var p *int = nil
	val := 42

	fmt.Println("p is nil:  ", IsNilPtr(p))           // true
	fmt.Println("&val is nil:", IsNilPtr(&val))        // false
	fmt.Println("Coalesce:  ", Coalesce(p, 100))     // 100
}
```

---

2\. Why Generics Alone Can't Replace `reflect` for `any`

- **Slices, maps, and functions are not `comparable`:** You cannot write `func IsNil[T any](v T) bool { return v == nil }` because `any` includes structs and ints, which cannot be compared to `nil`.
- **No "nil-able" type constraint in Go:** Go type constraints cannot express "any pointer, slice, map, chan, func, or interface" without boxing into `any`—which immediately reintroduces the typed-`nil` interface problem.
- **When to use which:** Use **generics** (`func IsNilPtr[T any](p *T) bool`) when working with concrete pointers `*T`, and fall back to **`reflect`** (`IsTrulyNil(x any)`) only when inspecting unknown interface values at runtime.

## Custom Is(target error) bool method

Implementing a custom **`Is(target error) bool`** method lets you define custom equality logic for `errors.Is`—such as matching errors by status code or category—while guarding against `nil` receivers so a typed `nil` never causes a panic.


```go
package main

import (
	"errors"
	"fmt"
)

type APIError struct {
	StatusCode int
	Message    string
}

// 1. Guard against nil receivers in Error() so fmt.Println(typedNilErr) never panics
func (e *APIError) Error() string {
	if e == nil {
		return "<nil APIError>"
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// 2. Custom Is() method invoked automatically by errors.Is(err, target)
func (e *APIError) Is(target error) bool {
	// Guard against nil receiver (typed nil)
	if e == nil {
		return target == nil
	}

	// Check if target is an *APIError (even if wrapped or different Message)
	var t *APIError
	if errors.As(target, &t) && t != nil {
		return e.StatusCode == t.StatusCode
	}

	return false
}

// Sentinel error representing any 404 APIError
var ErrNotFound = &APIError{StatusCode: 404}

func main() {
	err := fmt.Errorf("request failed: %w", &APIError{
		StatusCode: 404,
		Message:    "user 42 missing",
	})

	// Matches because both have StatusCode 404, ignoring Message!
	fmt.Println("Is ErrNotFound:", errors.Is(err, ErrNotFound)) // true

	// Safe even if a typed nil slips through
	var typedNil *APIError = nil
	var wrappedNil error = typedNil
	fmt.Println("Typed nil Is ErrNotFound:", errors.Is(wrappedNil, ErrNotFound)) // false (no panic!)
}
```



Key Takeaways

- **Always check `if e == nil` first:** In Go, methods on pointer receivers (`*APIError`) can be called on a `nil` pointer. Without `if e == nil`, reading `e.StatusCode` inside `Is()` or `Error()` will panic when a typed `nil` is passed to `errors.Is`.
- **`errors.Is` unwraps automatically:** You do not need to call `errors.Unwrap(e)` inside your `Is` method—`errors.Is` loops through the error chain and calls `Is(target)` on each layer for you.
- **Match by category, not pointer identity:** Without a custom `Is()` method, `errors.Is` compares `e == target` by pointer address, which fails when two separate `&APIError{StatusCode: 404}` instances are created.

## As(target any) bool

Implementing a custom **`As(target any) bool`** method lets an error type intercept `errors.As(err, &target)` to dynamically convert itself into a different error type or populate a target pointer—while guarding against `nil` receivers so a typed `nil` isn't extracted as a valid error.


```go
package main

import (
	"errors"
	"fmt"
)

// LegacyError represents an older error type callers might check for
type LegacyError struct {
	Code int
}

func (l *LegacyError) Error() string {
	return fmt.Sprintf("legacy code %d", l.Code)
}

// APIError is our newer error type
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e == nil {
		return "<nil APIError>"
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// Custom As() method invoked automatically by errors.As(err, &target)
func (e *APIError) As(target any) bool {
	// 1. Refuse to match if the receiver is a typed nil
	if e == nil {
		return false
	}

	// 2. Dynamically translate APIError into *LegacyError when requested
	if legacyTarget, ok := target.(**LegacyError); ok {
		*legacyTarget = &LegacyError{Code: e.StatusCode}
		return true
	}

	return false
}

func main() {
	err := fmt.Errorf("wrapped: %w", &APIError{
		StatusCode: 503,
		Message:    "service unavailable",
	})

	// 1. Standard errors.As still works for *APIError directly
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		fmt.Println("Matched APIError:", apiErr.Message) // "service unavailable"
	}

	// 2. Custom As() translates *APIError into *LegacyError on the fly!
	var legErr *LegacyError
	if errors.As(err, &legErr) {
		fmt.Println("Translated to LegacyError:", legErr.Error()) // "legacy code 503"
	}

	// 3. Typed nil is safely rejected by `if e == nil { return false }`
	var typedNil *APIError = nil
	var wrappedNil error = typedNil
	var legNil *LegacyError
	fmt.Println("Typed nil matched LegacyError:", errors.As(wrappedNil, &legNil)) // false!
}
```



How Custom `As` Works Under the Hood

- **Pointer-to-Pointer (`**T`):** Because callers pass `&legErr` (where `legErr` is `*LegacyError`), `target` inside `As(target any)` is a double pointer (`**LegacyError`).
- **Standard Matching Still Runs First:** `errors.As` checks if `err` is directly assignable to `target` *before* calling your custom `As(target)` method—so you only need to handle conversions to *other* types inside `As()`.
- **Preventing Typed-`nil` Extraction:** Returning `false` when `e == nil` stops `errors.As` from falsely succeeding on a typed `nil` when converting to another type. (Note: if a caller asks for `**APIError` directly, `errors.As` still matches assignability before `As()` runs.)

## errors.Join


**`errors.Join(errs ...error)`** combines multiple errors into a single `error` tree by discarding any untyped `nil` arguments—returning `nil` if all inputs are `nil`, or wrapping non-nil errors in a struct that implements `Unwrap() []error`.


```go
package main

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidEmail = errors.New("invalid email")
	ErrWeakPassword = errors.New("weak password")
)

type ValidationError struct {
	Field string
}

func (v *ValidationError) Error() string {
	return "validation failed on " + v.Field
}

func validateUser(email, password string) error {
	var e1, e2 error
	if email == "" {
		e1 = ErrInvalidEmail
	}
	if len(password) < 8 {
		e2 = &ValidationError{Field: "password"}
	}

	// Discards nil errors; returns nil if both e1 and e2 are nil
	return errors.Join(e1, e2)
}

func main() {
	// 1. All nil inputs -> returns clean untyped nil
	fmt.Println("Valid user:", validateUser("a@b.com", "supersecret") == nil) // true

	// 2. Multiple errors -> joined with "\n" and traversable as a tree
	err := validateUser("", "123")
	fmt.Println("Joined error:\n" + err.Error())

	// errors.Is and errors.As traverse every branch in Unwrap() []error
	fmt.Println("Has ErrInvalidEmail:", errors.Is(err, ErrInvalidEmail)) // true

	var valErr *ValidationError
	if errors.As(err, &valErr) {
		fmt.Println("Extracted field:", valErr.Field) // "password"
	}

	// 3. ⚠️ Typed nil trap still applies!
	var typedNil *ValidationError = nil
	joinedWithTypedNil := errors.Join(nil, typedNil)
	fmt.Println("Typed nil ignored by Join?:", joinedWithTypedNil == nil) // false!
}
```

Key Mechanics & Caveats

- **Multi-Error Tree (`Unwrap() []error`):** Instead of linear `Unwrap() error`, `errors.Join` returns a `*joinError` implementing `Unwrap() []error`. Both `errors.Is` and `errors.As` perform a depth-first traversal across every branch.
- **Untyped `nil` Filtering:** `errors.Join` checks `if err != nil` for each argument. If every argument is untyped `nil`, it returns `nil`.
- **The Typed `nil` Gotcha:** Because `errors.Join` filters via `if err != nil`, passing a **typed `nil`** (like `var p *ValidationError = nil`) passes the `err != nil` check and produces a non-nil joined error whose `.Error()` will panic if the receiver isn't nil-safe.

## errors.AsType\[T\]

Added in Go 1.26, **`errors.AsType[E error](err error) (E, bool)`** is a generic, compile-time type-safe replacement for `errors.As` that uses direct type assertions (`err.(E)`) instead of reflection to extract an error from a chain or tree.<https://pkg.go.dev/errors>

`errors.As` vs. `errors.AsType[E]`


```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("missing-file.txt")

	// ❌ OLD (Go 1.13+): Pre-declare variable, pass pointer-to-pointer, uses reflection
	var oldPathErr *fs.PathError
	if errors.As(err, &oldPathErr) {
		fmt.Println("Old As:", oldPathErr.Path)
	}

	// ✅ NEW (Go 1.26+): Inline type parameter, no pre-declared variable, zero reflection
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("New AsType:", pathErr.Path)
	}
}
```



Why It’s Better (and How It Works)

- **Eliminates reflection & runtime panics:** Because `E` is constrained to `error` (`[E error]`), the compiler prevents invalid calls like passing a non-pointer target or a type that doesn't implement `error`—mistakes that previously caused `errors.As` to panic at runtime.<https://pkg.go.dev/errors>
- **Faster execution:** Under the hood, `AsType` uses a direct type assertion (`err.(E)`) rather than `reflect.ValueOf` and `reflect.Type.AssignableTo`, avoiding reflection overhead and extra allocations.
- **Tighter variable scoping:** You no longer have to declare `var target *MyError` above an `if/else if` chain; each matched error stays scoped to its own `if` branch.<https://blog.jetbrains.com/go/2026/09/02/how-to-handle-errors-in-go/>
- **Still supports custom `As(any) bool`:** If an error doesn't directly match `E` via type assertion, `AsType` still falls back to calling `err.As(&target)` so custom `As` methods continue to work seamlessly.
- **Typed-`nil` caveat still applies:** Just like `errors.As`, if a typed `nil` `*MyError` is in the error tree, `err.(*MyError)` succeeds and returns `(nil, true)`—so you still should avoid returning typed `nil` pointers as `error`.

## Interface type parameters

When you pass an **interface** as the type argument `E` to `errors.AsType[E](err)`—including an **inline anonymous interface**—Go performs a **behavioral type assertion** (`err.(E)`), matching *any* error in the chain that implements those methods regardless of its concrete type.


```go
package main

import (
	"errors"
	"fmt"
	"net"
)

// Named interface extending error
type TemporaryError interface {
	error
	Temporary() bool
}

func handleNetworkCall(err error) {
	// 1. Inline anonymous interface: matches ANY error with Timeout() bool
	// (Note: E must satisfy `error`, so embed `error` alongside custom methods)
	if timeoutErr, ok := errors.AsType[interface {
		error
		Timeout() bool
	}](err); ok && timeoutErr.Timeout() {
		fmt.Println("Request timed out, retrying...")
		return
	}

	// 2. Named interface: matches any error implementing Temporary() bool
	if tempErr, ok := errors.AsType[TemporaryError](err); ok && tempErr.Temporary() {
		fmt.Println("Temporary failure, backing off...")
		return
	}

	// 3. Standard library interface (net.Error)
	if netErr, ok := errors.AsType[net.Error](err); ok {
		fmt.Println("Network error:", netErr.Error())
	}
}
```

Key Details to Remember

- **Must embed `error`:** Because `errors.AsType` is constrained by `[E error]`, an inline interface like `interface{ Timeout() bool }` alone will fail to compile unless it includes `error` (`interface{ error; Timeout() bool }`).
- **Decouples callers from concrete types:** Your error-handling code doesn't need to import or know about specific driver or package error structs—any error satisfying the behavior matches automatically.
- **No double-pointer confusion:** Previously with `errors.As`, matching an interface required declaring `var t net.Error` and passing `&t` (a pointer to an interface). With `errors.AsType[net.Error](err)`, you pass the interface type directly.
