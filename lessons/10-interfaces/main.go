// Lesson 10: Interfaces
//
// Goal: Work with interface values via reflection — unwrapping, type assertions,
// and the nil-interface edge cases.
//
// Key insight: reflect.ValueOf(x) already unwraps one interface layer, so you
// get the concrete dynamic value (Kind Ptr/Struct/...), NOT Kind Interface.
// To observe the interface slot itself, take the address of an interface variable
// and call Elem() on the pointer: reflect.ValueOf(&x).Elem() (Kind Interface);
// a second .Elem() unwraps it to the concrete value.
//
// Run: make run-10-interfaces

package main

import (
	"fmt"
	"io"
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
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

// Greeter Person for pointer-receiver Implements example (matches README)
type (
	Greeter interface{ Greet() string }
	Person  struct{ Name string }
)

func (p *Person) Greet() string { return "Hi, " + p.Name }

func main() {
	// ------------------------------------------------------------------
	// 1. Gotcha (not getting the interface)
	// ------------------------------------------------------------------
	fmt.Println("--- Interface unwrapping ---")
	var r Reader = &StringReader{data: "hello, reflection"}
	v := reflect.ValueOf(r)

	// ValueOf receives r as an any, so the interface is already unwrapped:
	fmt.Printf("v.Kind() = %v\n", v.Kind()) // ptr                (dynamic type is *StringReader)
	fmt.Printf("v.Type() = %v\n", v.Type()) // *main.StringReader (not main.Reader - the interface)

	// .Elem() on the pointer dereferences it to the struct value:
	concrete := v.Elem()
	fmt.Printf("concrete.Kind() = %v\n", concrete.Kind()) // struct
	fmt.Printf("concrete.Type() = %v\n", concrete.Type()) // main.StringReader (the concrete type)

	// ------------------------------------------------------------------
	// 2. Getting the interface
	// ------------------------------------------------------------------
	fmt.Println("\n--- Dynamic type ---")
	// reflect.ValueOf always unwraps one level of interface, so you can't get
	// a Kind=interface Value directly from it. Instead, take a pointer to an
	// interface variable and Elem() it:
	var s any = "hello"
	fmt.Printf("reflect.TypeOf(s) = %v\n", reflect.TypeOf(s)) // string

	// Going through the interface:
	vs := reflect.ValueOf(&s).Elem()                            // the first .Elem() gets the interface
	fmt.Printf("vs.Kind() = %v (Interface)\n", vs.Kind())       // Kind = interface
	fmt.Printf("vs.Elem().Kind() = %v\n", vs.Elem().Kind())     // string (the second .Elem() gets the value)
	fmt.Printf("vs.Elem().String() = %q\n", vs.Elem().String()) // "hello"

	// ------------------------------------------------------------------
	// 3. Type assertion via reflection
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type assertion via reflection ---")
	var val any = "not an int"
	vVal := reflect.ValueOf(&val).Elem() // Kind = Interface

	// Check the underlying concrete type
	intType := reflect.TypeFor[int]()
	if vVal.Kind() == reflect.Interface {
		concreteType := vVal.Elem().Type()
		if concreteType == intType {
			fmt.Println("It's an int")
		} else {
			fmt.Printf("It's a %s, not an int\n", concreteType) // <- string
		}
	}

	// Simpler: Interface() + type assertion
	if str, ok := vVal.Interface().(string); ok {
		fmt.Printf("It's a string: %q\n", str) // <- string
	}

	// ------------------------------------------------------------------
	// 4. Nil interface edge cases
	// ------------------------------------------------------------------
	fmt.Println("\n--- Nil interface edge cases ---")

	// (a) A truly nil interface (untyped nil)
	var nilIface any = nil                                               // interface: type slot = nil, value slot = nil
	vNilBox := reflect.ValueOf(&nilIface).Elem()                         // Kind Interface
	fmt.Printf("nil interface: TypeOf=%v\n", reflect.TypeOf(nilIface))   // <nil>
	vNil := reflect.ValueOf(nilIface)                                    // returns invalid reflect.Value
	fmt.Printf("nil interface: IsValid=%v\n", vNil.IsValid())            // false
	fmt.Printf("&nilIface.Elem(): Kind=%v  IsNil=%v  Elem.IsValid=%v\n", // Kind=interface, IsNil=true, IsValid=false
		vNilBox.Kind(), vNilBox.IsNil(), vNilBox.Elem().IsValid())

	// (b) A typed nil pointer stored in an interface — NOT a nil interface!
	var nilPtr *StringReader = nil     // SA4023(related information): the lhs of the comparison gets its value from here and has a concrete type
	var typedNilReader Reader = nilPtr // typed nil pointer stored in an interface

	// SA4023: comparison always false (interface has concrete type); this is the point of this example!
	// checking for untyped nil: ... == nil
	fmt.Printf("typed nil Reader == nil: %v\n", typedNilReader == nil)                 // false (SA4023: this comparison is never true)
	fmt.Printf("reflect.TypeOf(typedNilReader): %v\n", reflect.TypeOf(typedNilReader)) // *main.StringReader

	// ValueOf unwraps the interface and returns the valid nil *StringReader pointer
	vTyped := reflect.ValueOf(typedNilReader)
	fmt.Printf("ValueOf(typedNilReader): IsValid=%v Kind=%v IsNil=%v\n",
		vTyped.IsValid(), vTyped.Kind(), vTyped.IsNil()) // IsValid=true Kind=ptr IsNil=true

	// The interface slot itself holds a type, so it is not nil; the pointer inside is:
	vBox := reflect.ValueOf(&typedNilReader).Elem() // Kind Interface
	fmt.Printf("&typedNilReader.Elem(): Kind=%v  IsNil=%v  Elem.IsNil=%v\n",
		vBox.Kind(), vBox.IsNil(), vBox.Elem().IsNil()) // Kind=interface  IsNil=false  Elem.IsNil=true

	// (c) The same typed nil stored in any
	var iface2 any = nilPtr
	vIface2 := reflect.ValueOf(iface2)
	fmt.Printf("ValueOf(nil *StringReader in any): IsValid=%v Kind=%v IsNil=%v\n",
		vIface2.IsValid(), vIface2.Kind(), vIface2.IsNil()) // IsValid=true Kind=ptr IsNil=true

	// ------------------------------------------------------------------
	// 5. Checking if a value implements an interface
	// ------------------------------------------------------------------
	fmt.Println("\n--- Implements check ---")
	readerType := reflect.TypeFor[Reader]()                                                                      // the Reader interface type
	fmt.Printf("*StringReader implements Reader: %v\n", reflect.TypeFor[*StringReader]().Implements(readerType)) // true
	fmt.Printf("StringReader implements Reader: %v\n", reflect.TypeFor[StringReader]().Implements(readerType))   // false (method on pointer)

	// Another example with pointer receiver (like in README)
	var g Greeter = &Person{Name: "Ada"}
	v2 := reflect.ValueOf(&g).Elem()                                                                                  // Kind == Interface
	fmt.Printf("v2.Elem().Type() = %v\n", v2.Elem().Type())                                                           // *main.Person
	fmt.Printf("*Person implements Greeter: %v\n", reflect.TypeFor[*Person]().Implements(reflect.TypeFor[Greeter]())) // true

	// ------------------------------------------------------------------
	// 6. Getting a method from an interface value
	// ------------------------------------------------------------------
	fmt.Println("\n--- Calling interface methods via reflection ---")
	sr := &StringReader{data: "xyz"}
	vReader := reflect.ValueOf(sr) // vReader is Kind=Ptr; its method set includes Read
	mRead := vReader.MethodByName("Read")
	if mRead.IsValid() {
		buf := make([]byte, 5)
		res := mRead.Call([]reflect.Value{reflect.ValueOf(buf)})
		fmt.Printf("Read returned: n=%v, err=%v\n", res[0].Interface(), res[1].Interface()) // Read returned: n=3, err=<nil>
		fmt.Printf("Buffer content: %q\n", string(buf))                                     // Buffer content: "xyz\x00\x00"
	}
}
