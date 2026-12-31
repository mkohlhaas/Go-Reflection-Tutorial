// Lesson 8: Pointers
//
// Goal: Work with pointers via reflection — reflect.New, Elem(), nil checks,
// Addr(), and Pointer().
//
// Key insight: reflect.ValueOf(&x).Elem() gives you a settable reference to x.
// reflect.New(t) allocates a zero value of type t and returns a *t (as a reflect.Value).
//
// Run: make run-08-pointers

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
	pi := reflect.New(reflect.TypeFor[int]())             // allocate an int
	fmt.Printf("%v\n", pi)                                // 0x74cbbd9a128
	fmt.Printf("pi.Type() = %v\n", pi.Type())             // *int
	fmt.Printf("pi.Kind() = %v\n", pi.Kind())             // ptr
	fmt.Printf("pi.IsNil()= %v\n", pi.IsNil())            // false
	fmt.Printf("pi.Elem() = %v\n", pi.Elem().Interface()) // 0 (zero int)
	fmt.Printf("pi.Elem() = %v\n", pi.Elem())             // 0 (zero int)

	// Set through the pointer
	pi.Elem().SetInt(42)
	fmt.Printf("%v\n", pi.Elem().Kind())                                // int (deref with .Elem())
	fmt.Printf("After SetInt: pi.Elem() = %v\n", pi.Elem().Interface()) // 42
	fmt.Printf("After SetInt: pi.Elem() = %v\n", pi.Elem())             // 42

	// Allocate a *Config
	pc := reflect.New(reflect.TypeFor[Config]())
	pc.Elem().FieldByName("Host").SetString("example.com")
	pc.Elem().FieldByName("Port").SetInt(443)
	fmt.Printf("Allocated Config: %+v\n", pc.Elem().Interface()) // {Host:example.com Port:443}
	fmt.Printf("Allocated Config: %+v\n", pc.Elem())             // {Host:example.com Port:443}

	// ------------------------------------------------------------------
	// 2. Elem() — dereference a pointer Value (already covered)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Elem() ---")
	n := 7
	vp := reflect.ValueOf(&n)
	fmt.Printf("vp.Kind()   = %v\n", vp.Kind())                       // ptr
	fmt.Printf("vp.Kind()   = %v\n", vp.Type())                       // *int
	fmt.Printf("vp.Elem().Kind() = %v\n", vp.Elem().Kind())           // int
	fmt.Printf("vp.Elem().Interface() = %d\n", vp.Elem().Interface()) // 7
	fmt.Printf("vp.Elem().Interface() = %v\n", vp.Elem())             // 7

	// Elem() on a non-pointer panics:
	// reflect.ValueOf(7).Elem() // ⚠️ panics

	// ------------------------------------------------------------------
	// 3. Nil pointers
	// ------------------------------------------------------------------
	fmt.Println("\n--- Nil pointers ---")
	var nilPtr *int = nil // typed nil pointer
	vNil := reflect.ValueOf(nilPtr)
	fmt.Printf("nil *int: IsNil=%v\n", vNil.IsNil()) // true

	var nilCfg *Config = nil // typed nil pointer
	vNilCfg := reflect.ValueOf(nilCfg)
	fmt.Printf("nil *Config: IsNil=%v\n", vNilCfg.IsNil()) // true

	// Elem() on a nil pointer returns an invalid zero Value (it does not panic):
	eNil := vNil.Elem()                                                              // we cannot dereference (doesn't panic)
	fmt.Printf("nil *int Elem(): IsValid=%v Kind=%v\n", eNil.IsValid(), eNil.Kind()) // false, invalid (but it's invalid)

	// ------------------------------------------------------------------
	// 4. Addr() — get a pointer to an addressable value
	// ------------------------------------------------------------------
	fmt.Println("\n--- Addr() ---")
	s := Config{Host: "localhost", Port: 8080}
	fmt.Printf("%v\n", reflect.ValueOf(&s).Type())        // *main.Config
	fmt.Printf("%v\n", reflect.ValueOf(&s).Elem().Type()) // main.Config (deref)
	vs := reflect.ValueOf(&s).Elem()                      // addressable struct value
	fmt.Printf("vs.CanAddr() = %v\n", vs.CanAddr())       // true

	addr := vs.Addr()                                                                                   // reflect.Value of *Config
	fmt.Printf("%v\n", addr)                                                                            // &{localhost 8080}
	fmt.Printf("addr.Type() = %v\n", addr.Type())                                                       // *main.Config
	fmt.Printf("addr.Elem().FieldByName(\"Host\") = %q\n", addr.Elem().FieldByName("Host").Interface()) // "localhost"
	fmt.Printf("addr.Elem().FieldByName(\"Host\") = %q\n", addr.Elem().FieldByName("Host"))             // "localhost"

	// ------------------------------------------------------------------
	// 5. UnsafePointer (advanced — use with care)
	// ------------------------------------------------------------------
	fmt.Println("\n--- UnsafePointer ---")
	// .Pointer() returns the address as a uintptr. .UnsafePointer() returns unsafe.Pointer.
	// These let you do pointer arithmetic / interop with C, but break type safety.
	// Generally avoid unless you need unsafe.
	up := vp.Pointer()                               // uintptr (not a reflect.Value, we're in C-land now!)
	fmt.Printf("vp.Pointer() = %#x (uintptr)\n", up) // 0x21d73d682140 (uintptr)

	// Demonstrate that Pointer() gives the underlying address
	a := 123
	va := reflect.ValueOf(&a)
	fmt.Printf("a = %d, address = %#x\n", a, va.Pointer()) // a = 123, address = 0x21d73d682158
	fmt.Printf("%v\n", &a)                                 // 0x21d73d682158

	// ------------------------------------------------------------------
	// 6. Pointer to pointer
	// ------------------------------------------------------------------
	fmt.Println("\n--- Pointer to pointer ---")
	pp := reflect.New(reflect.PointerTo(reflect.TypeFor[int]()))                    // **int
	pp.Elem().Set(reflect.New(reflect.TypeFor[int]()))                              // set *int inside to a new *int
	pp.Elem().Elem().SetInt(99)                                                     // **int -> *int -> int = 99
	fmt.Printf("pp.Elem().Elem().Interface() = %v\n", pp.Elem().Elem().Interface()) // 99

	// ------------------------------------------------------------------
	// 7. Common pattern: modify via pointer receiver
	// ------------------------------------------------------------------
	fmt.Println("\n--- Modify via pointer pattern ---")
	c := Config{Host: "old", Port: 0}
	vc := reflect.ValueOf(&c)
	vc.Elem().FieldByName("Host").SetString("updated")
	vc.Elem().FieldByName("Port").SetInt(9000)
	fmt.Printf("c = %+v\n", c) // {Host:updated Port:9000}
}
