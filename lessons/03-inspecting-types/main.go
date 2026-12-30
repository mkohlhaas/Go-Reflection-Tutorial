// Lesson 3: Inspecting Types
//
// Goal: Master the reflect.Type interface — Kind, Name, PkgPath, String,
// Comparable, Implements, NumMethod, Method, and composite type introspection.
//
// Run: make run-03-inspecting-types

package main

import (
	"fmt"
	"reflect"
)

// Person is a custom type with methods to demonstrate method-set inspection.
type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string { return "Hi, I'm " + p.Name }
func (p Person) Birthday()     { p.Age++ } // value receiver: mutates only a copy

type Employee struct {
	Person
	ID string
}

func (e Employee) Work() string { return e.Name + " is working" }

// StringReader implements Reader using a pointer receiver.
type StringReader struct{}

func (r *StringReader) Read(p []byte) (int, error) { return 0, nil }

func main() {
	// ------------------------------------------------------------------
	// 1. reflect.Type basics
	// ------------------------------------------------------------------
	fmt.Println("--- reflect.Type basics ---")
	var x any = 42
	t := reflect.TypeOf(x)

	fmt.Printf("Type:      %v\n", t)           // int
	fmt.Printf("Kind:      %v\n", t.Kind())    // int
	fmt.Printf("Name:      %q\n", t.Name())    // "int"
	fmt.Printf("PkgPath:   %q\n", t.PkgPath()) // ""
	fmt.Printf("String:    %q\n", t.String())  // "int"

	// ------------------------------------------------------------------
	// 2. Named types vs unnamed types
	// ------------------------------------------------------------------
	fmt.Println("\n--- Named vs unnamed ---")
	type myInt int
	fmt.Printf("int:        Name=%q PkgPath=%q\n", reflect.TypeFor[int]().Name(), reflect.TypeFor[int]().PkgPath())           // Name="int"   PkgPath=""
	fmt.Printf("myInt:      Name=%q PkgPath=%q\n", reflect.TypeFor[myInt]().Name(), reflect.TypeFor[myInt]().PkgPath())       // Name="myInt" PkgPath="main"
	fmt.Printf("[]int:      Name=%q PkgPath=%q\n", reflect.TypeFor[[]int]().Name(), reflect.TypeFor[[]int]().PkgPath())       // Name=""      PkgPath=""
	fmt.Printf("struct{}{}: Name=%q PkgPath=%q\n", reflect.TypeFor[struct{}]().Name(), reflect.TypeFor[struct{}]().PkgPath()) // Name=""      PkgPath=""

	// ------------------------------------------------------------------
	// 3. Composite kinds
	// ------------------------------------------------------------------
	fmt.Println("\n--- Composite kinds ---")
	show := func(label string, v any) {
		t := reflect.TypeOf(v)
		fmt.Printf("%-18s Kind=%-10s NumMethod=%d\n", label, t.Kind(), t.NumMethod())
	}
	show("[]int", []int{1, 2})                          // Kind=slice   NumMethod=0
	show("[3]int", [3]int{1, 2, 3})                     // Kind=array   NumMethod=0
	show("map[string]int", map[string]int{})            // Kind=map     NumMethod=0
	show("*Person", &Person{})                          // Kind=ptr     NumMethod=2
	show("Person", Person{})                            // Kind=struct  NumMethod=2
	show("chan int", chan int(nil))                     // Kind=chan    NumMethod=0
	show("func(int) int", func(i int) int { return i }) // Kind=func    NumMethod=0
	show("any(42) unwrapped", any(42))                  // Kind=int     NumMethod=0

	// Careful: a nil interface has no underlying type
	fmt.Println("Kind of nil any: (no type - reflect.TypeOf returns nil)")

	// ------------------------------------------------------------------
	// 4. Method sets (NumMethod, Method, MethodByName)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Method sets ---")
	tp := reflect.TypeFor[Person]()
	fmt.Printf("Person has %d methods:\n", tp.NumMethod()) // 2
	for i := 0; i < tp.NumMethod(); i++ {
		m := tp.Method(i) // Birthday, Greet
		fmt.Printf("  %d: %s  (type: %v)\n", i, m.Name, m.Type)
	}

	// MethodByName
	m, ok := tp.MethodByName("Greet")
	if ok {
		fmt.Printf("\nMethodByName(\"Greet\"): found=%v  name=%s  type=%v\n", ok, m.Name, m.Type) // <- true, Greet, func(main.Person) string
	} else {
		fmt.Println("\nMethodByName(\"Greet\"): not found")
	}

	// Embedded/promoted methods
	fmt.Println("\n--- Promoted methods (embedded struct) ---")
	te := reflect.TypeFor[Employee]()
	fmt.Printf("Employee has %d methods:\n", te.NumMethod()) // 3
	for i := 0; i < te.NumMethod(); i++ {
		m := te.Method(i) // Birthday, Greet, Work
		fmt.Printf("  %d: %s\n", i, m.Name)
	}

	// ------------------------------------------------------------------
	// 5. Comparable and Implements
	// ------------------------------------------------------------------
	fmt.Println("\n--- Comparable / Implements ---")
	fmt.Printf("int Comparable: %v\n", reflect.TypeFor[int]().Comparable())           // true
	fmt.Printf("[]int Comparable: %v\n", reflect.TypeFor[[]int]().Comparable())       // false (slices are NOT comparable)
	fmt.Printf("struct{} Comparable: %v\n", reflect.TypeFor[struct{}]().Comparable()) // true

	// Check if a type implements an interface (using reflect.TypeFor on the interface type)
	// Core rule:
	// Value receiver:   func  (T) M() → M belongs to both T and *T.
	// Pointer receiver: func (*T) M() → M belongs only to *T.
	type Reader interface{ Read([]byte) (int, error) }
	rt := reflect.TypeFor[Reader]() // the Reader interface type (pointer receiver)
	fmt.Printf("\n*Reader interface type: %v\n", rt)
	fmt.Printf("StringReader implements Reader:  %v\n", reflect.TypeFor[StringReader]().Implements(rt))  // false
	fmt.Printf("*StringReader implements Reader: %v\n", reflect.TypeFor[*StringReader]().Implements(rt)) // true (you have to pass a pointer so Read can be called)

	// ------------------------------------------------------------------
	// 6. Type identity and assignability
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type identity ---")
	a := reflect.TypeFor[int]()
	b := reflect.TypeFor[myInt]()
	fmt.Printf("int == myInt: %v (AssignableTo: %v)\n", a == b, b.AssignableTo(a)) // false
}
