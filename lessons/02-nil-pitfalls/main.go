// Lesson 2: Nil Interface Pitfalls
//
// Goal: Understand the three classic nil-related panics when using reflection,
// and learn a safe pattern for checking nil values of any type.
//
// Run: make run-02-nil-pitfalls

package main

import (
	"fmt"
	"reflect"
)

// nillableKinds reports whether k is a kind that can be nil.
func nillableKinds(k reflect.Kind) bool {
	switch k {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return true
	}
	return false
}

// isNil safely checks if any value passed as any is nil without panicking.
// It handles untyped nil ("truly nil") and typed nils (pointers, slices, maps, chans, funcs, interfaces).
func isNil(x any) bool {
	if x == nil {
		return true // Catches untyped nil
	}
	v := reflect.ValueOf(x)
	return nillableKinds(v.Kind()) && v.IsNil()
}

type StringReader struct{}

// Read implements Reader interface
func (r *StringReader) Read(p []byte) (int, error) {
	return 0, nil
}

func main() {
	// ------------------------------------------------------------------
	// 1. Calling .Kind() on a nil reflect.Type panics
	// ------------------------------------------------------------------
	fmt.Println("=== Pitfall 1: .Kind() on nil reflect.Type ===")

	var x any = nil
	t := reflect.TypeOf(x)
	fmt.Printf("reflect.TypeOf(nil any) = %v\n", t) // <nil>

	// t.Kind() would panic here. Guard instead:
	if t == nil {
		fmt.Println("t is nil — cannot call Kind()") // <-
	} else {
		fmt.Printf("Kind: %v\n", t.Kind())
	}

	// ------------------------------------------------------------------
	// 2. Typed nil vs untyped nil (the "non-nil nil" trap)
	// ------------------------------------------------------------------
	fmt.Println("\n=== Pitfall 2: Typed nil vs untyped nil ===")

	var nilPtr *StringReader = nil                                     // typed nil pointer
	var nilAny any = nilPtr                                            // wrapped in any -> typed nil interface
	fmt.Printf("nilAny == nil: %v\n", nilAny == nil)                   // false
	fmt.Printf("reflect.TypeOf(nilAny): %v\n", reflect.TypeOf(nilAny)) // *main.StringReader
	fmt.Printf("%v\n", reflect.TypeOf(nilAny).Kind())                  // ptr

	vNilAny := reflect.ValueOf(nilAny)
	fmt.Printf("%v\n", reflect.ValueOf(nilAny).Kind())                   // ptr (ptr is a nillabale kind)
	fmt.Printf("reflect.ValueOf(nilAny).IsNil(): %v\n", vNilAny.IsNil()) // true

	// Contrast with untyped nil:
	var untypedNil any = nil
	fmt.Printf("\nuntypedNil == nil: %v\n", untypedNil == nil)                 // true
	fmt.Printf("reflect.TypeOf(untypedNil): %v\n", reflect.TypeOf(untypedNil)) // <nil>

	// ------------------------------------------------------------------
	// 3. Calling .IsNil() on non-nillable kinds panics
	// ------------------------------------------------------------------
	fmt.Println("\n=== Pitfall 3: .IsNil() on non-nillable kind ===")

	v := reflect.ValueOf(42)
	// v.IsNil() // ⚠️ panics

	// Safe: check Kind first using the nillableKinds helper
	if nillableKinds(v.Kind()) {
		fmt.Printf("IsNil: %v\n", v.IsNil())
	} else {
		fmt.Println("Not a nillable kind — cannot call IsNil()") // <-
	}

	// ------------------------------------------------------------------
	// 4. Safe isNil helper
	// ------------------------------------------------------------------
	fmt.Println("\n=== Safe isNil helper ===")

	cases := []any{
		nil,                  // untyped nil                  | true
		(*int)(nil),          // typed nil pointer            | true
		(*StringReader)(nil), // typed nil pointer to struct  | true
		([]int)(nil),         // typed nil slice              | true
		int(42),              // non-nil value                | false
		"hello",              // non-nil string               | false
		[]int{1, 2, 3},       // non-nil slice                | false
	}

	for _, c := range cases {
		fmt.Printf("isNil(%T) = %v\n", c, isNil(c))
	}
}
