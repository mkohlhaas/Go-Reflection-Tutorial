// Lesson 15: Nil Interface Pitfalls
//
// Goal: Understand the three classic nil-related panics when using reflection,
// and learn a safe pattern for checking nil values of any type.
//
// Run: go run ./lessons/15-nil-pitfalls

package main

import (
	"fmt"
	"reflect"
)

// isNil safely checks if any value passed as any is nil without panicking.
// It handles both untyped nil and typed nil pointers.
func isNil(x any) bool {
	if x == nil {
		return true // Catches untyped nil
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil() // Safely catches typed nil
	}
	return false
}

type StringReader struct {
	data string
}

func (r *StringReader) Read(p []byte) (int, error) {
	return 0, nil
}

func main() {
	// ------------------------------------------------------------------
	// 1. Calling .Kind() on a nil reflect.Type panics
	// ------------------------------------------------------------------
	fmt.Println("=== Pitfall 1: .Kind() on nil reflect.Type ===")

	var x any = nil
	t := reflect.TypeOf(x) // Returns nil!
	fmt.Printf("reflect.TypeOf(nil any) = %v\n", t)

	// t.Kind() would panic here. Guard instead:
	if t == nil {
		fmt.Println("t is nil — cannot call Kind()")
	} else {
		fmt.Printf("Kind: %v\n", t.Kind())
	}

	// ------------------------------------------------------------------
	// 2. Typed nil vs untyped nil (the "non-nil nil" trap)
	// ------------------------------------------------------------------
	fmt.Println("\n=== Pitfall 2: Typed nil vs untyped nil ===")

	var nilPtr *StringReader = nil          // typed nil pointer
	var nilAny any = nilPtr                 // wrapped in any -> typed nil interface
	fmt.Printf("nilAny == nil: %v\n", nilAny == nil)             // false!
	fmt.Printf("reflect.TypeOf(nilAny): %v\n", reflect.TypeOf(nilAny)) // *main.StringReader

	vNilAny := reflect.ValueOf(nilAny)
	fmt.Printf("reflect.ValueOf(nilAny).IsNil(): %v\n", vNilAny.IsNil()) // true

	// Contrast with untyped nil:
	var untypedNil any = nil
	fmt.Printf("\nuntypedNil == nil: %v\n", untypedNil == nil)     // true
	fmt.Printf("reflect.TypeOf(untypedNil): %v\n", reflect.TypeOf(untypedNil)) // nil

	// ------------------------------------------------------------------
	// 3. Calling .IsNil() on non-nillable kinds panics
	// ------------------------------------------------------------------
	fmt.Println("\n=== Pitfall 3: .IsNil() on non-nillable kind ===")

	v := reflect.ValueOf(42)
	// v.IsNil() // PANIC: reflect: call of reflect.Value.IsNil on int Value

	// Safe: check Kind first
	if v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface ||
		v.Kind() == reflect.Slice || v.Kind() == reflect.Map ||
		v.Kind() == reflect.Chan || v.Kind() == reflect.Func {
		fmt.Printf("IsNil: %v\n", v.IsNil())
	} else {
		fmt.Println("Not a nillable kind — cannot call IsNil()")
	}

	// ------------------------------------------------------------------
	// 4. Safe isNil helper
	// ------------------------------------------------------------------
	fmt.Println("\n=== Safe isNil helper ===")

	cases := []any{
		nil,                                          // untyped nil
		(*int)(nil),                                  // typed nil pointer
		(*StringReader)(nil),                         // typed nil pointer to struct
		int(42),                                      // non-nil value
		"hello",                                      // non-nil string
		[]int{1, 2, 3},                               // non-nil slice
	}

	for i, c := range cases {
		fmt.Printf("isNil(%v) = %v\n", c, isNil(c))
		_ = i
	}

	fmt.Println("\nDone — these three pitfalls cause most reflection nil panics.")
}
