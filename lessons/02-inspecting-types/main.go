// Lesson 2: Inspecting Types
//
// Goal: Master the reflect.Type interface — Kind, Name, PkgPath, String,
// Comparable, Implements, NumMethod, Method, and composite type introspection.
//
// Run: go run ./lessons/02-inspecting-types

package main

import (
	"fmt"
	"reflect"
)

// A custom type with methods to demonstrate method-set inspection.
type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string { return "Hi, I'm " + p.Name }
func (p Person) Birthday()     { p.Age++ }

type Employee struct {
	Person
	ID string
}

func (e Employee) Work() string { return e.Name + " is working" }

func main() {
	// ------------------------------------------------------------------
	// 1. reflect.Type basics
	// ------------------------------------------------------------------
	fmt.Println("--- reflect.Type basics ---")
	var x interface{} = 42
	t := reflect.TypeOf(x)

	fmt.Printf("Type:      %v\n", t)
	fmt.Printf("Kind:      %v\n", t.Kind())
	fmt.Printf("Name:      %q\n", t.Name())    // empty for unnamed types (int is named though)
	fmt.Printf("PkgPath:   %q\n", t.PkgPath()) // "" for built-in types
	fmt.Printf("String:    %q\n", t.String())

	// ------------------------------------------------------------------
	// 2. Named types vs unnamed types
	// ------------------------------------------------------------------
	fmt.Println("\n--- Named vs unnamed ---")
	type myInt int
	fmt.Printf("int:        Name=%q PkgPath=%q\n", reflect.TypeOf(int(0)).Name(), reflect.TypeOf(int(0)).PkgPath())
	fmt.Printf("myInt:      Name=%q PkgPath=%q\n", reflect.TypeOf(myInt(7)).Name(), reflect.TypeOf(myInt(7)).PkgPath())
	fmt.Printf("[]int:      Name=%q PkgPath=%q\n", reflect.TypeOf([]int{}).Name(), reflect.TypeOf([]int{}).PkgPath())
	fmt.Printf("struct{}{}: Name=%q PkgPath=%q\n", reflect.TypeOf(struct{}{}).Name(), reflect.TypeOf(struct{}{}).PkgPath())

	// ------------------------------------------------------------------
	// 3. Composite kinds
	// ------------------------------------------------------------------
	fmt.Println("\n--- Composite kinds ---")
	show := func(label string, v interface{}) {
		t := reflect.TypeOf(v)
		fmt.Printf("%-18s Kind=%-10s NumMethod=%d\n", label, t.Kind(), t.NumMethod())
	}
	show("[]int", []int{1, 2})
	show("[3]int", [3]int{1, 2, 3})
	show("map[string]int", map[string]int{})
	show("*Person", &Person{})
	show("Person", Person{})
	show("chan int", chan int(nil))
	show("func(int) int", func(i int) int { return i })
	show("interface{} (non-nil)", interface{}(42))
	// Careful: a nil interface has no underlying type
	fmt.Println("Kind of nil interface{}: (no type - reflect.TypeOf returns nil)")

	// ------------------------------------------------------------------
	// 4. Method sets (NumMethod, Method, MethodByName)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Method sets ---")
	p := Person{Name: "Ada", Age: 30}
	tp := reflect.TypeOf(p)
	fmt.Printf("Person has %d methods:\n", tp.NumMethod())
	for i := 0; i < tp.NumMethod(); i++ {
		m := tp.Method(i)
		fmt.Printf("  %d: %s  (type: %v)\n", i, m.Name, m.Type)
	}

	// MethodByName
	m, ok := tp.MethodByName("Greet")
	fmt.Printf("\nMethodByName(\"Greet\"): found=%v  name=%s  type=%v\n", ok, m.Name, m.Type)

	// Embedded/promoted methods
	fmt.Println("\n--- Promoted methods (embedded struct) ---")
	e := Employee{Person: Person{Name: "Bob"}, ID: "E1"}
	te := reflect.TypeOf(e)
	fmt.Printf("Employee has %d methods:\n", te.NumMethod())
	for i := 0; i < te.NumMethod(); i++ {
		m := te.Method(i)
		fmt.Printf("  %d: %s\n", i, m.Name)
	}

	// ------------------------------------------------------------------
	// 5. Comparable and Implements
	// ------------------------------------------------------------------
	fmt.Println("\n--- Comparable / Implements ---")
	fmt.Printf("int Comparable: %v\n", reflect.TypeOf(int(0)).Comparable())
	fmt.Printf("[]int Comparable: %v\n", reflect.TypeOf([]int{}).Comparable()) // slices are NOT comparable
	fmt.Printf("struct{} Comparable: %v\n", reflect.TypeOf(struct{}{}).Comparable())

	// Check if a type implements an interface (using reflect.TypeOf on the interface type)
	type Reader interface{ Read([]byte) (int, error) }
	rt := reflect.TypeOf((*Reader)(nil)).Elem() // the Reader interface type
	fmt.Printf("\n*Reader interface type: %v\n", rt)
	fmt.Printf("Person implements Reader: %v\n", reflect.TypeOf(p).Implements(rt))
	fmt.Printf("*Person implements Reader: %v\n", reflect.TypeOf(&p).Implements(rt))

	// ------------------------------------------------------------------
	// 6. Type identity and assignability
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type identity ---")
	a := reflect.TypeOf(int(0))
	b := reflect.TypeOf(myInt(0))
	fmt.Printf("int == myInt: %v (AssignableTo: %v)\n", a == b, b.AssignableTo(a))

	fmt.Println("\nDone — see lessons/03-inspecting-values for reflect.Value")
}
