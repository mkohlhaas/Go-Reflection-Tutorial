// Lesson 4: Inspecting Values
//
// Goal: Master reflect.Value — Kind, Type, Interface, IsValid, IsNil,
// CanInterface, and zero values.
//
// Run: go run ./lessons/04-inspecting-values

package main

import (
	"fmt"
	"reflect"
)

type Server struct {
	host string // unexported
	Port int    // exported
}

func main() {
	// ------------------------------------------------------------------
	// 1. reflect.Value basics
	// ------------------------------------------------------------------
	fmt.Println("--- reflect.Value basics ---")
	n := 42
	v := reflect.ValueOf(n)

	fmt.Printf("Value:  %v\n", v)
	fmt.Printf("Kind:   %v\n", v.Kind())
	fmt.Printf("Type:   %v\n", v.Type())
	fmt.Printf("IsValid: %v\n", v.IsValid())

	// ------------------------------------------------------------------
	// 2. Getting the concrete value back (Interface + type assertion)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Interface() round trip ---")
	back := v.Interface().(int)
	fmt.Printf("v.Interface().(int) = %d\n", back)

	// ------------------------------------------------------------------
	// 3. IsValid — the zero Value
	// ------------------------------------------------------------------
	fmt.Println("\n--- IsValid ---")
	var zero reflect.Value // zero Value
	fmt.Printf("zero Value.IsValid() = %v\n", zero.IsValid())
	fmt.Printf("zero Value.Kind() = %v (reflect.Invalid; does not panic)\n", zero.Kind())
	// Calling Type() or Interface() on an invalid Value panics:
	// fmt.Println(zero.Type()) // PANIC

	// ------------------------------------------------------------------
	// 4. IsNil — works on pointers, slices, maps, channels, funcs, interfaces
	// ------------------------------------------------------------------
	fmt.Println("\n--- IsNil ---")
	var ptr *int = nil
	vptr := reflect.ValueOf(ptr)
	fmt.Printf("*int(nil).IsNil() = %v\n", vptr.IsNil())

	var sl []int = nil
	vsl := reflect.ValueOf(sl)
	fmt.Printf("[]int(nil).IsNil() = %v\n", vsl.IsNil())

	var mp map[string]int = nil
	vmp := reflect.ValueOf(mp)
	fmt.Printf("map[string]int(nil).IsNil() = %v\n", vmp.IsNil())

	var ch chan int = nil
	vch := reflect.ValueOf(ch)
	fmt.Printf("chan int(nil).IsNil() = %v\n", vch.IsNil())

	var fn func() = nil
	vfn := reflect.ValueOf(fn)
	fmt.Printf("func()(nil).IsNil() = %v\n", vfn.IsNil())

	var iface any = nil
	viface := reflect.ValueOf(iface)
	fmt.Printf("any(nil).IsValid() = %v (zero Value, IsNil not applicable)\n", viface.IsValid())

	// IsNil works on non-zero pointer/slice/map/chan/func/interface Values:
	var iface2 any = (*int)(nil)
	viface2 := reflect.ValueOf(iface2)
	fmt.Printf("any(nil *int).IsNil() = %v\n", viface2.IsNil())

	// IsNil on non-nil-kind panics:
	// reflect.ValueOf(42).IsNil() // PANIC (Kind is Int, not a nil-able kind)

	// ------------------------------------------------------------------
	// 5. CanInterface — unexported fields are not safe to recover
	// ------------------------------------------------------------------
	fmt.Println("\n--- CanInterface ---")
	s := Server{host: "internal", Port: 8080}
	vs := reflect.ValueOf(s)

	// Port is exported -> Interface() works
	vPort := vs.FieldByName("Port")
	fmt.Printf("Port: CanInterface=%v  Interface=%v\n", vPort.CanInterface(), vPort.Interface())

	// host is unexported -> Interface() panics; CanInterface is false
	vHost := vs.FieldByName("host")
	fmt.Printf("host: CanInterface=%v\n", vHost.CanInterface())
	// fmt.Println(vHost.Interface()) // PANIC: reflect: reflect.Value.Interface of unexported field

	// ------------------------------------------------------------------
	// 6. Zero values
	// ------------------------------------------------------------------
	fmt.Println("\n--- Zero values ---")
	zeroInt := reflect.Zero(reflect.TypeOf(int(0)))
	fmt.Printf("reflect.Zero(int) = %v (Kind=%v)\n", zeroInt.Interface(), zeroInt.Kind())

	zeroStruct := reflect.Zero(reflect.TypeOf(Server{}))
	fmt.Printf("reflect.Zero(Server) = %+v\n", zeroStruct.Interface())

	// ------------------------------------------------------------------
	// 7. Type assertions via reflection
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type assertion via reflection ---")
	var anything any = "hello"
	vAny := reflect.ValueOf(anything)
	if s, ok := vAny.Interface().(string); ok {
		fmt.Printf("It's a string: %q\n", s)
	}

	// Check assignability at the Type level
	strType := reflect.TypeOf((*string)(nil)).Elem()
	fmt.Printf("Is string assignable to string: %v\n", reflect.TypeOf("").AssignableTo(strType))

	fmt.Println("\nDone — see lessons/05-structs for struct field inspection")
}
