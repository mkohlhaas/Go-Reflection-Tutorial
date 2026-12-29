// Lesson 9: Interfaces
//
// Goal: Work with interface values via reflection — unwrapping, type assertions,
// and the nil-interface edge cases.
//
// Key insight: reflect.ValueOf(x) where x is an interface gives you a Value whose
// Kind is Interface. Use .Elem() to unwrap to the concrete value inside.
//
// Run: go run ./lessons/09-interfaces

package main

import (
	"fmt"
	"reflect"
)

type Reader interface {
	Read([]byte) (int, error)
}

type StringReader struct {
	data string
	pos  int
}

func (r *StringReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, fmt.Errorf("EOF")
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func main() {
	// ------------------------------------------------------------------
	// 1. An interface value wraps a concrete type + value
	// ------------------------------------------------------------------
	fmt.Println("--- Interface unwrapping ---")
	var r Reader = &StringReader{data: "hello, reflection"}
	v := reflect.ValueOf(r)

	fmt.Printf("v.Kind() = %v\n", v.Kind())   // Interface
	fmt.Printf("v.Type()   = %v\n", v.Type()) // main.Reader (the interface type)

	// .Elem() unwraps the interface to the concrete value
	concrete := v.Elem()
	fmt.Printf("concrete.Kind() = %v\n", concrete.Kind()) // Ptr (because we stored *StringReader)
	fmt.Printf("concrete.Type() = %v\n", concrete.Type()) // *main.StringReader

	// ------------------------------------------------------------------
	// 2. Getting the dynamic (concrete) type
	// ------------------------------------------------------------------
	fmt.Println("\n--- Dynamic type ---")
	// reflect.ValueOf always unwraps one level of interface, so you can't get
	// a Kind=Interface Value directly from it. Instead, take a pointer to an
	// interface variable and Elem() it:
	var s interface{} = "hello"
	vs := reflect.ValueOf(&s).Elem() // Kind = Interface
	fmt.Printf("vs.Kind() = %v (Interface)\n", vs.Kind())
	fmt.Printf("vs.Elem().Kind() = %v\n", vs.Elem().Kind())     // String
	fmt.Printf("vs.Elem().String() = %q\n", vs.Elem().String()) // "hello"

	// Alternatively, reflect.TypeOf gives the concrete type directly:
	fmt.Printf("reflect.TypeOf(s) = %v\n", reflect.TypeOf(s)) // string

	// ------------------------------------------------------------------
	// 3. Type assertion via reflection
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type assertion via reflection ---")
	var val interface{} = "not an int"
	vVal := reflect.ValueOf(&val).Elem() // Kind = Interface

	// Check the underlying concrete type
	intType := reflect.TypeOf(int(0))
	if vVal.Kind() == reflect.Interface {
		concreteType := vVal.Elem().Type()
		if concreteType == intType {
			fmt.Println("It's an int")
		} else {
			fmt.Printf("It's a %s, not an int\n", concreteType)
		}
	}

	// Simpler: Interface() + type assertion
	if str, ok := vVal.Interface().(string); ok {
		fmt.Printf("It's a string: %q\n", str)
	}

	// ------------------------------------------------------------------
	// 4. Nil interface edge cases
	// ------------------------------------------------------------------
	fmt.Println("\n--- Nil interface edge cases ---")

	// (a) A truly nil interface
	var nilIface interface{} = nil
	vNil := reflect.ValueOf(nilIface)
	fmt.Printf("nil interface: TypeOf=%v\n", reflect.TypeOf(nilIface)) // <nil>
	fmt.Printf("nil interface: IsValid=%v\n", vNil.IsValid())          // false

	// (b) A typed nil pointer stored in an interface — NOT a nil interface!
	//     reflect.ValueOf unwraps the interface, so a typed-nil interface looks
	//     like a nil/zero Value. The concrete type is still recoverable via
	//     reflect.TypeOf (which receives the interface by value and preserves it).
	var nilReader Reader = nil
	vTypedNil := reflect.ValueOf(nilReader)
	fmt.Printf("typed nil Reader: IsValid=%v (reflect.ValueOf sees nil interface)\n", vTypedNil.IsValid())

	// The Gotcha: reflect.TypeOf(typedNilReader) returns nil when the interface
	// itself is nil (because there's no concrete type to report).
	fmt.Printf("reflect.TypeOf(nilReader) = %v (nil interface -> nil type)\n", reflect.TypeOf(nilReader))

	// To inspect a possibly-typed-nil interface safely, pass a pointer to it:
	vTypedNilSafe := reflect.ValueOf(&nilReader).Elem() // Kind = Interface
	fmt.Printf("via &nilReader.Elem(): Kind=%v  IsNil=%v\n", vTypedNilSafe.Kind(), vTypedNilSafe.IsNil())

	// (c) Concrete nil pointer wrapped in interface{} — IsNil works on the unwrapped value
	var nilPtr *StringReader = nil
	var iface2 interface{} = nilPtr
	vIface2 := reflect.ValueOf(&iface2).Elem() // Kind = Interface
	fmt.Printf("iface2 (nil *StringReader in interface{}): IsNil=%v\n", vIface2.IsNil())

	// ------------------------------------------------------------------
	// 5. Checking if a value implements an interface
	// ------------------------------------------------------------------
	fmt.Println("\n--- Implements check ---")
	sr := &StringReader{data: "x"}
	readerType := reflect.TypeOf((*Reader)(nil)).Elem() // the Reader interface type
	fmt.Printf("*StringReader implements Reader: %v\n", reflect.TypeOf(sr).Implements(readerType))
	fmt.Printf("StringReader implements Reader: %v\n", reflect.TypeOf(StringReader{}).Implements(readerType)) // false (method on pointer)

	// ------------------------------------------------------------------
	// 6. Getting a method from an interface value
	// ------------------------------------------------------------------
	fmt.Println("\n--- Calling interface methods via reflection ---")
	vReader := reflect.ValueOf(sr)
	// vReader is Kind=Ptr; its method set includes Read
	mRead := vReader.MethodByName("Read")
	if mRead.IsValid() {
		buf := make([]byte, 5)
		res := mRead.Call([]reflect.Value{reflect.ValueOf(buf)})
		fmt.Printf("Read returned: n=%v, err=%v\n", res[0].Interface(), res[1].Interface())
		fmt.Printf("Buffer content: %q\n", string(buf))
	}

	fmt.Println("\nDone — see lessons/10-channels for channel reflection")
}
