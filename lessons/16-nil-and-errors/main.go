// Lesson 16: Nil Types and Error Interfaces
//
// Goal: Safely detect nil values through reflection, and understand how typed
// nil values leak through the `error` interface (errors.Is/As/Join/AsType,
// custom Is/As methods).
//
// Run: go run ./lessons/16-nil-and-errors

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"reflect"
)

// ------------------------------------------------------------------
// 1. IsTrulyNil: safe reflection nil check
// ------------------------------------------------------------------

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

// ------------------------------------------------------------------
// 2. Custom error types
// ------------------------------------------------------------------

type MyError struct {
	Msg string
}

func (e *MyError) Error() string {
	return e.Msg
}

// BUG: Returns a concrete pointer (*MyError), which gets boxed into the `error` interface.
func brokenCheck(fail bool) error {
	var err *MyError = nil
	if fail {
		err = &MyError{Msg: "something failed"}
	}
	return err // When fail == false, returns error(Type: *MyError, Value: nil)
}

// FIX: Always return the `error` interface type (or an explicit untyped `nil`).
func fixedCheck(fail bool) error {
	if fail {
		return &MyError{Msg: "something failed"}
	}
	return nil // Returns error(Type: nil, Value: nil)
}

// ------------------------------------------------------------------
// 3. errors.Is and errors.As with a typed nil
// ------------------------------------------------------------------

type CodeError struct {
	Code int
}

func (e *CodeError) Error() string {
	return fmt.Sprintf("code: %d", e.Code)
}

func getTypedNilError() error {
	var err *CodeError = nil
	return err // Returns error(Type: *CodeError, Value: nil)
}

// ------------------------------------------------------------------
// 4. Generic nil check
// ------------------------------------------------------------------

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

// ------------------------------------------------------------------
// 5. Custom Is(target error) bool (and custom As, used in section 6)
// ------------------------------------------------------------------

type APIError struct {
	StatusCode int
	Message    string
}

// Guard against nil receivers in Error() so fmt.Println(typedNilErr) never panics
func (e *APIError) Error() string {
	if e == nil {
		return "<nil APIError>"
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// Custom Is() method invoked automatically by errors.Is(err, target)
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

// ------------------------------------------------------------------
// 6. Custom As(target any) bool
// ------------------------------------------------------------------

// LegacyError represents an older error type callers might check for
type LegacyError struct {
	Code int
}

func (l *LegacyError) Error() string {
	return fmt.Sprintf("legacy code %d", l.Code)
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

// ------------------------------------------------------------------
// 7. errors.Join
// ------------------------------------------------------------------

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

// ------------------------------------------------------------------
// 8. errors.AsType[E]
// ------------------------------------------------------------------

func demoAsType() {
	_, err := os.Open("missing-file.txt")

	// OLD (Go 1.13+): Pre-declare variable, pass pointer-to-pointer, uses reflection
	var oldPathErr *fs.PathError
	if errors.As(err, &oldPathErr) {
		fmt.Println("Old As:", oldPathErr.Path)
	}

	// NEW (Go 1.26+): Inline type parameter, no pre-declared variable, zero reflection
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("New AsType:", pathErr.Path)
	}
}

// ------------------------------------------------------------------
// 9. Interface type parameters in errors.AsType
// ------------------------------------------------------------------

// Named interface extending error
type TemporaryError interface {
	error
	Temporary() bool
}

// temporaryNetError satisfies the inline anonymous interface, TemporaryError,
// and net.Error so all three AsType branches below can demonstrate matching.
type temporaryNetError struct{}

func (temporaryNetError) Error() string   { return "i/o timeout" }
func (temporaryNetError) Timeout() bool   { return true }
func (temporaryNetError) Temporary() bool { return true }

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

func main() {
	// ------------------------------------------------------------------
	fmt.Println("=== IsTrulyNil: safe reflection nil check ===")
	var untypedNil any = nil
	var typedNil *int = nil
	var nilSlice []string = nil
	var number int = 42

	fmt.Println("Untyped nil:", IsTrulyNil(untypedNil)) // true
	fmt.Println("Typed nil:  ", IsTrulyNil(typedNil))   // true (typedNil == nil in any would be false!)
	fmt.Println("Nil slice:  ", IsTrulyNil(nilSlice))   // true
	fmt.Println("Integer 42: ", IsTrulyNil(number))     // false (does not panic!)

	// ------------------------------------------------------------------
	fmt.Println("\n=== Custom error types ===")
	err1 := brokenCheck(false)
	fmt.Println("brokenCheck != nil:", err1 != nil) // true! (Trapped by typed nil)

	err2 := fixedCheck(false)
	fmt.Println("fixedCheck  != nil:", err2 != nil) // false! (Clean untyped nil)

	// ------------------------------------------------------------------
	fmt.Println("\n=== errors.Is and errors.As with a typed nil ===")
	err := getTypedNilError()

	// 1. errors.Is compares comparable values directly (err == target)
	var targetNil *CodeError = nil
	fmt.Println("errors.Is(err, (*CodeError)(nil)):", errors.Is(err, targetNil)) // true!
	fmt.Println("errors.Is(err, nil):             ", errors.Is(err, nil))        // false!

	// 2. errors.As checks type assignability via reflection, even if the pointer is nil
	var extracted *CodeError
	if errors.As(err, &extracted) {
		fmt.Println("errors.As matched! extracted == nil:", extracted == nil) // true!
		// fmt.Println(extracted.Code) // PANIC: runtime error: invalid memory address or nil pointer dereference
	}

	// ------------------------------------------------------------------
	fmt.Println("\n=== Generic nil check ===")
	var p *int = nil
	val := 42

	fmt.Println("p is nil:  ", IsNilPtr(p))      // true
	fmt.Println("&val is nil:", IsNilPtr(&val))  // false
	fmt.Println("Coalesce:  ", Coalesce(p, 100)) // 100

	// ------------------------------------------------------------------
	fmt.Println("\n=== Custom Is(target error) bool ===")
	err = fmt.Errorf("request failed: %w", &APIError{
		StatusCode: 404,
		Message:    "user 42 missing",
	})

	// Matches because both have StatusCode 404, ignoring Message!
	fmt.Println("Is ErrNotFound:", errors.Is(err, ErrNotFound)) // true

	// Safe even if a typed nil slips through
	var typedNilAPI *APIError = nil
	var wrappedNil error = typedNilAPI
	fmt.Println("Typed nil Is ErrNotFound:", errors.Is(wrappedNil, ErrNotFound)) // false (no panic!)

	// ------------------------------------------------------------------
	fmt.Println("\n=== Custom As(target any) bool ===")
	err = fmt.Errorf("wrapped: %w", &APIError{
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
	var typedNilAPI2 *APIError = nil
	var wrappedNil2 error = typedNilAPI2
	var legNil *LegacyError
	fmt.Println("Typed nil matched LegacyError:", errors.As(wrappedNil2, &legNil)) // false!

	// ------------------------------------------------------------------
	fmt.Println("\n=== errors.Join ===")
	// 1. All nil inputs -> returns clean untyped nil
	fmt.Println("Valid user:", validateUser("a@b.com", "supersecret") == nil) // true

	// 2. Multiple errors -> joined with "\n" and traversable as a tree
	err = validateUser("", "123")
	fmt.Println("Joined error:\n" + err.Error())

	// errors.Is and errors.As traverse every branch in Unwrap() []error
	fmt.Println("Has ErrInvalidEmail:", errors.Is(err, ErrInvalidEmail)) // true

	var valErr *ValidationError
	if errors.As(err, &valErr) {
		fmt.Println("Extracted field:", valErr.Field) // "password"
	}

	// 3. Typed nil trap still applies!
	var typedNilVal *ValidationError = nil
	joinedWithTypedNil := errors.Join(nil, typedNilVal)
	fmt.Println("Typed nil ignored by Join?:", joinedWithTypedNil == nil) // false!

	// ------------------------------------------------------------------
	fmt.Println("\n=== errors.AsType[E] ===")
	demoAsType()

	// ------------------------------------------------------------------
	fmt.Println("\n=== Interface type parameters ===")
	handleNetworkCall(temporaryNetError{})
}
