// Lesson 1: Foundations
//
// Goal: Understand the two entry points into Go's reflect package,
// reflect.TypeOf and reflect.ValueOf, and the difference between Kind and Type.
//
// Run: make run-01-foundations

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

	var x any = 42

	t := reflect.TypeOf(x)  // returns reflect.Type
	v := reflect.ValueOf(x) // returns reflect.Value

	fmt.Printf("TypeOf(42)  = %v  (kind: %v)\n", t, t.Kind()) // int int
	fmt.Printf("ValueOf(42) = %v  (kind: %v)\n", v, v.Kind()) // 42  int

	// ------------------------------------------------------------------
	// 2. Kind vs Type
	// ------------------------------------------------------------------
	// Kind is the "category" of a type (Int, Struct, Slice, Map, Ptr, ...).
	// Type is the full identity, including package path and name for named types.
	//
	// Example: type myInt int  -> Kind is int, Type is main.myInt

	type myInt int
	var mi any = myInt(7)

	fmt.Println("\n--- Kind vs Type ---")
	fmt.Printf("value: %v\n", mi)                        // 7
	fmt.Printf("Type : %v\n", reflect.TypeOf(mi))        // main.myInt
	fmt.Printf("Kind : %v\n", reflect.TypeOf(mi).Kind()) // Int

	// ------------------------------------------------------------------
	// 3. The full range of Kinds
	// ------------------------------------------------------------------
	fmt.Println("\n--- Common Kinds ---")
	showKind := func(x any) {
		fmt.Printf("%-15T -> Kind: %v\n", x, reflect.TypeOf(x).Kind())
	}
	showKind(int(0))           // int
	showKind(float64(0))       // float64
	showKind("hello")          // string
	showKind(true)             // bool
	showKind([]int{1, 2})      // slice
	showKind(map[string]int{}) // map
	showKind(&struct{}{})      // ptr
	showKind(struct{}{})       // struct
	showKind(func() {})        // func
	showKind(chan int(nil))    // chan
	showKind([3]int{1, 2, 3})  // array
	showKind(any(42))          // int

	// Careful: a nil interface has no underlying type
	fmt.Println("Kind of nil any: (no type - reflect.TypeOf returns nil)")

	// ------------------------------------------------------------------
	// 4. Untyped nil interface values ("truly nil")
	// ------------------------------------------------------------------
	fmt.Println("\n--- Nil interface ---")
	var nilIface any = nil
	fmt.Printf("TypeOf(nil any) = %v\n", reflect.TypeOf(nilIface))                       // <nil> (cannot chain any methods; would ⚠️ panic)
	fmt.Printf("ValueOf(nil any) = %v\n", reflect.ValueOf(nilIface))                     // <invalid reflect.Value>
	fmt.Printf("ValueOf(nil any).IsValid() = %v\n", reflect.ValueOf(nilIface).IsValid()) // false
	fmt.Printf("ValueOf(nil any).Kind() = %v\n", reflect.ValueOf(nilIface).Kind())       // invalid
	// fmt.Printf("ValueOf(nil any).IsNil() = %v\n", reflect.ValueOf(nilIface).IsNil())   // ⚠️ panics (IsNil on zero Value)

	// ------------------------------------------------------------------
	// 5. Getting the concrete value back
	// ------------------------------------------------------------------
	fmt.Println("\n--- Round trip ---")
	n := 99
	vn := reflect.ValueOf(n)
	back := vn.Interface().(int)                                // type assert back to concrete type
	fmt.Printf("ValueOf(%d).Interface().(int) = %d\n", n, back) // 99

	// ------------------------------------------------------------------
	// 6. One reflect.Value type, methods depend on Kind
	// ------------------------------------------------------------------
	// reflect.Value is one concrete type that can wrap any kind. Methods
	// like Int() and Len() exist on every reflect.Value, but panic if the
	// wrapped value's Kind doesn't support them.
	fmt.Println("\n--- One Value type, kind-specific methods ---")
	iv := reflect.ValueOf(42)
	fmt.Printf("int   : Kind=%v Int()=%d\n", iv.Kind(), iv.Int()) // int 42
	// iv.Len() // ⚠️ panics: call of reflect.Value.Len on int Value

	sv := reflect.ValueOf([]int{1, 2})
	fmt.Printf("slice : Kind=%v Len()=%d\n", sv.Kind(), sv.Len()) // slice 2
	// sv.Int() // ⚠️ panics: call of reflect.Value.Int on slice Value
}
