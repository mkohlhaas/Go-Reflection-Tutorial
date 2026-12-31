// Lesson 14: Performance & Best Practices
//
// Goal: Understand when to use reflection, when to avoid it, and how to use
// it responsibly.
//
// Key points:
//   - Reflection is slow (type lookups, dynamic dispatch, no inlining).
//   - Avoid reflection in hot paths; prefer concrete code or code generation.
//   - Prefer `go generate` / generics (Go 1.18+) over reflection when possible.
//   - Cache reflect.Type values; they are comparable and safe to reuse.
//   - Use `unsafe` only as a last resort.
//   - Recover from panics when calling reflection on untrusted input.
//
// Run: make run-14-best-practices

package main

import (
	"fmt"
	"reflect"
	"sync"
	"time"
)

type User struct {
	ID   int
	Name string
}

// ------------------------------------------------------------------
// Anti-pattern: reflection in a hot loop
// ------------------------------------------------------------------

func GetNameReflect(u any) string {
	// Assumes u is *User; contrast with SafeField below.
	v := reflect.ValueOf(u).Elem().FieldByName("Name")
	return v.String()
}

func GetNameDirect(u User) string {
	return u.Name
}

// ------------------------------------------------------------------
// Best practice: cache reflect.Type
// ------------------------------------------------------------------
var userType = reflect.TypeFor[User]()

func IsUser(v any) bool {
	return reflect.TypeOf(v) == userType
}

// ------------------------------------------------------------------
// Best practice: recover from reflection panics
// ------------------------------------------------------------------

// SafeField safely reads a string field from a pointer to a struct.
// It returns ("", false) if the field is missing, unexported, or not a string.
func SafeField(u any, name string) (string, bool) {
	// Recover as a safety net (defense in depth) — the checks below already
	// handle all expected invalid inputs. This demonstrates the pattern:
	// "Recover from panics when reflecting on untrusted input."
	defer func() {
		if r := recover(); r != nil {
			// intentionally ignore panic value; checks above cover all cases
			_ = r
		}
	}()

	v := reflect.ValueOf(u)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return "", false
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return "", false
	}
	f := v.FieldByName(name)
	if !f.IsValid() || !f.CanInterface() || f.Kind() != reflect.String {
		return "", false
	}
	return f.String(), true
}

// ------------------------------------------------------------------
// Benchmark comparison
// ------------------------------------------------------------------
func bench(name string, n int, f func()) {
	start := time.Now()
	for range n {
		f()
	}
	fmt.Printf("%-25s %d iterations in %v\n", name, n, time.Since(start))
}

func main() {
	u := User{ID: 1, Name: "Ada"}
	n := 10_000_000

	fmt.Println("--- Direct vs reflection (benchmarks) ---")
	bench("direct access", n, func() { _ = GetNameDirect(u) })
	bench("reflection", n, func() { _ = GetNameReflect(&u) })

	fmt.Println("\n--- Cached type comparison ---")
	fmt.Printf("IsUser(User{}): %v\n", IsUser(User{}))
	fmt.Printf("IsUser(42): %v\n", IsUser(42))

	fmt.Println("\n--- Safe field access ---")
	name, ok := SafeField(&u, "Name")
	fmt.Printf("SafeField(&u, Name) = %q, ok=%v\n", name, ok)
	name, ok = SafeField(&u, "Nope")
	fmt.Printf("SafeField(&u, Nope) = %q, ok=%v\n", name, ok)
	name, ok = SafeField(42, "x")
	fmt.Printf("SafeField(42, x)    = %q, ok=%v\n", name, ok)

	// ------------------------------------------------------------------
	// Best practices summary
	// ------------------------------------------------------------------
	fmt.Println("\n--- Best practices checklist ---")
	checks := []string{
		"[ ] Prefer concrete code / generics over reflection in hot paths",
		"[ ] Cache reflect.Type values for repeated comparisons",
		"[ ] Check CanSet() before Set*, CanInterface() before Interface()",
		"[ ] Check IsValid() before using the result of FieldByName / MapIndex / MethodByName",
		"[ ] Use reflect.ValueOf(&x).Elem() to obtain settable values",
		"[ ] Recover from panics when reflecting on untrusted input",
		"[ ] Avoid unsafe.Pointer unless you truly need it",
		"[ ] Consider go generate / codegen instead of reflection for boilerplate",
	}
	for _, c := range checks {
		fmt.Println(c)
	}

	// ------------------------------------------------------------------
	// A sync-safe type registry example (reflection used once at registration)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type registry (reflection at registration time) ---")
	reg := NewTypeRegistry()
	reg.Register(User{})
	reg.Register(Point{})
	fmt.Printf("Registered types: %v\n", reg.Types())                // [main.User main.Point]
	fmt.Printf("Is registered User: %v\n", reg.IsRegistered(User{})) // true
	fmt.Printf("Is registered int: %v\n", reg.IsRegistered(int(0)))  // false
}

type Point struct{ X, Y int }

// TypeRegistry stores reflect.Type values (cached) for fast membership checks.
type TypeRegistry struct {
	mu    sync.RWMutex
	types map[reflect.Type]struct{}
}

func NewTypeRegistry() *TypeRegistry {
	return &TypeRegistry{types: make(map[reflect.Type]struct{})}
}

func (r *TypeRegistry) Register(v any) {
	t := reflect.TypeOf(v)
	if t == nil {
		return // ignore nil (no type)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.types[t] = struct{}{}
}

func (r *TypeRegistry) IsRegistered(v any) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.types[reflect.TypeOf(v)]
	return ok
}

func (r *TypeRegistry) Types() []reflect.Type {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]reflect.Type, 0, len(r.types))
	for t := range r.types {
		out = append(out, t)
	}
	return out
}
