// Lesson 1: Foundations
//
// Goal: Understand the two entry points into Go's reflect package,
// reflect.TypeOf and reflect.ValueOf, and the difference between Kind and Type.
//
// Run: go run ./lessons/01-foundations

package main

import (
	"fmt"
	"reflect"
)

func main() {
	// ------------------------------------------------------------------
	// 1. The basic idea
	// ------------------------------------------------------------------
	// Go is statically typed, but an interface value can hold any concrete
	// type at runtime. Reflection lets us inspect and manipulate that hidden
	// concrete type and value.
	//
	// The two doorways into reflection are:
	//   reflect.TypeOf(x)  -> reflect.Type   (describes the TYPE)
	//   reflect.ValueOf(x) -> reflect.Value  (describes the VALUE / DATA)

	var x interface{} = 42

	t := reflect.TypeOf(x)  // reflect.Type
	v := reflect.ValueOf(x) // reflect.Value

	fmt.Printf("TypeOf(42)  = %v  (kind: %v)\n", t, t.Kind())
	fmt.Printf("ValueOf(42) = %v  (kind: %v)\n", v, v.Kind())

	// ------------------------------------------------------------------
	// 2. Kind vs Type
	// ------------------------------------------------------------------
	// Kind is the "category" of a type (Int, Struct, Slice, Map, Ptr, ...).
	// Type is the full identity, including package path and name for named types.
	//
	// Example: type MyInt int  -> Kind is Int, Type is main.myInt

	type myInt int
	var mi interface{} = myInt(7)

	fmt.Println("\n--- Kind vs Type ---")
	fmt.Printf("value: %v\n", mi)
	fmt.Printf("Kind : %v\n", reflect.TypeOf(mi).Kind()) // Int
	fmt.Printf("Type : %v\n", reflect.TypeOf(mi))        // main.myInt

	// ------------------------------------------------------------------
	// 3. The full range of Kinds
	// ------------------------------------------------------------------
	fmt.Println("\n--- Common Kinds ---")
	showKind := func(label string, x interface{}) {
		fmt.Printf("%-20T -> Kind: %v\n", x, reflect.TypeOf(x).Kind())
	}
	showKind("int", int(0))
	showKind("float64", float64(0))
	showKind("string", "hello")
	showKind("bool", true)
	showKind("[]int", []int{1, 2})
	showKind("map[string]int", map[string]int{})
	showKind("*struct{}", &struct{}{})
	showKind("struct{}", struct{}{})
	showKind("func()", func() {})
	showKind("chan int", chan int(nil))
	showKind("array", [3]int{1, 2, 3})
	showKind("interface{} (non-nil)", interface{}(42))
	// Careful: a nil interface has no underlying type
	fmt.Println("Kind of nil interface{}: (no type - reflect.TypeOf returns nil)")

	// ------------------------------------------------------------------
	// 4. Nil interface values
	// ------------------------------------------------------------------
	fmt.Println("\n--- Nil interface ---")
	var nilIface interface{} = nil
	fmt.Printf("TypeOf(nil interface{}) = %v\n", reflect.TypeOf(nilIface)) // <nil>
	// reflect.ValueOf(nil interface{}) returns the zero Value; IsValid() is false
	fmt.Printf("ValueOf(nil interface{}).IsValid() = %v\n", reflect.ValueOf(nilIface).IsValid())

	// ------------------------------------------------------------------
	// 5. Getting the concrete value back
	// ------------------------------------------------------------------
	fmt.Println("\n--- Round trip ---")
	n := 99
	vn := reflect.ValueOf(n)
	back := vn.Interface().(int) // type assert back to concrete type
	fmt.Printf("ValueOf(%d).Interface().(int) = %d\n", n, back)
}
