// Lesson 8: Pointers
//
// Goal: Work with pointers via reflection — reflect.New, Elem(), nil checks,
// Addr(), and Pointer().
//
// Key insight: reflect.ValueOf(&x).Elem() gives you a settable reference to x.
// reflect.New(t) allocates a zero value of type t and returns a *t (as a reflect.Value).
//
// Run: go run ./lessons/08-pointers

package main

import (
	"fmt"
	"reflect"
)

type Config struct {
	Host string
	Port int
}

func main() {
	// ------------------------------------------------------------------
	// 1. reflect.New — allocate a zero value of a type, get a pointer
	// ------------------------------------------------------------------
	fmt.Println("--- reflect.New ---")

	// Allocate an *int (pointer to zero int)
	pi := reflect.New(reflect.TypeOf(int(0)))
	fmt.Printf("pi.Type() = %v\n", pi.Type())               // *int
	fmt.Printf("pi.Kind()   = %v\n", pi.Kind())             // Ptr
	fmt.Printf("pi.IsNil()  = %v\n", pi.IsNil())            // false
	fmt.Printf("pi.Elem()   = %v\n", pi.Elem().Interface()) // 0 (zero int)

	// Set through the pointer
	pi.Elem().SetInt(42)
	fmt.Printf("After SetInt: pi.Elem() = %v\n", pi.Elem().Interface())

	// Allocate a *Config
	pc := reflect.New(reflect.TypeOf(Config{}))
	pc.Elem().FieldByName("Host").SetString("example.com")
	pc.Elem().FieldByName("Port").SetInt(443)
	fmt.Printf("Allocated Config: %+v\n", pc.Elem().Interface())

	// ------------------------------------------------------------------
	// 2. Elem() — dereference a pointer Value
	// ------------------------------------------------------------------
	fmt.Println("\n--- Elem() ---")
	n := 7
	vp := reflect.ValueOf(&n)
	fmt.Printf("vp.Kind()   = %v (Ptr)\n", vp.Kind())
	fmt.Printf("vp.Elem().Kind() = %v (Int)\n", vp.Elem().Kind())
	fmt.Printf("vp.Elem().Interface() = %d\n", vp.Elem().Interface())

	// Elem() on a non-pointer panics:
	// reflect.ValueOf(7).Elem() // PANIC

	// ------------------------------------------------------------------
	// 3. Nil pointers
	// ------------------------------------------------------------------
	fmt.Println("\n--- Nil pointers ---")
	var nilPtr *int = nil
	vNil := reflect.ValueOf(nilPtr)
	fmt.Printf("nil *int: IsNil=%v\n", vNil.IsNil())

	var nilCfg *Config = nil
	vNilCfg := reflect.ValueOf(nilCfg)
	fmt.Printf("nil *Config: IsNil=%v\n", vNilCfg.IsNil())

	// Elem() on a nil pointer returns an invalid zero Value (it does not panic):
	eNil := vNil.Elem()
	fmt.Printf("nil *int Elem(): IsValid=%v Kind=%v\n", eNil.IsValid(), eNil.Kind())

	// ------------------------------------------------------------------
	// 4. Addr() — get a pointer to an addressable value
	// ------------------------------------------------------------------
	fmt.Println("\n--- Addr() ---")
	s := Config{Host: "localhost", Port: 8080}
	vs := reflect.ValueOf(&s).Elem()                // addressable struct value
	fmt.Printf("vs.CanAddr() = %v\n", vs.CanAddr()) // true

	addr := vs.Addr()                             // reflect.Value of *Config
	fmt.Printf("addr.Type() = %v\n", addr.Type()) // *Config
	fmt.Printf("addr.Elem().FieldByName(\"Host\") = %q\n", addr.Elem().FieldByName("Host").Interface())

	// ------------------------------------------------------------------
	// 5. UnsafePointer (advanced — use with care)
	// ------------------------------------------------------------------
	fmt.Println("\n--- UnsafePointer ---")
	// .Pointer() returns the address as a uintptr. .UnsafePointer() returns unsafe.Pointer.
	// These let you do pointer arithmetic / interop with C, but break type safety.
	// Generally avoid unless you need unsafe.
	up := vp.Pointer() // uintptr
	fmt.Printf("vp.Pointer() = %#x (uintptr)\n", up)

	// Demonstrate that Pointer() gives the underlying address
	var a int = 123
	va := reflect.ValueOf(&a)
	fmt.Printf("a = %d, address = %#x\n", a, va.Pointer())

	// ------------------------------------------------------------------
	// 6. Pointer to pointer
	// ------------------------------------------------------------------
	fmt.Println("\n--- Pointer to pointer ---")
	pp := reflect.New(reflect.PointerTo(reflect.TypeOf(int(0)))) // **int
	pp.Elem().Set(reflect.New(reflect.TypeOf(int(0))))           // set *int inside to a new *int
	pp.Elem().Elem().SetInt(99)                                  // **int -> *int -> int = 99
	fmt.Printf("pp.Elem().Elem().Interface() = %v\n", pp.Elem().Elem().Interface())

	// ------------------------------------------------------------------
	// 7. Common pattern: modify via pointer receiver
	// ------------------------------------------------------------------
	fmt.Println("\n--- Modify via pointer pattern ---")
	c := Config{Host: "old", Port: 0}
	vc := reflect.ValueOf(&c)
	vc.Elem().FieldByName("Host").SetString("updated")
	vc.Elem().FieldByName("Port").SetInt(9000)
	fmt.Printf("c = %+v\n", c)

	fmt.Println("\nDone — see lessons/09-functions-methods for calling code dynamically")
}
