// Lesson 3 extra: Value vs Pointer Receiver Method Sets
//
// Goal: See how a pointer-receiver method changes the method set of a type,
// its pointer type, embedded structs, and interface satisfaction.
//
// Core rule:
//   - Value receiver (T)    -> method belongs to both T and *T.
//   - Pointer receiver (*T) -> method belongs only to *T.
//
// Run: make run-03-pointer-receiver

package main

import (
	"fmt"
	"reflect"
)

type Person struct {
	Name string
	Age  int
}

// Consistent pointer-receiver API: all methods belong only to *Person.
func (p *Person) Greet() string  { return "Hi, I'm " + p.Name }
func (p *Person) Birthday()      { p.Age++ } // pointer receiver: mutates the original
func (p *Person) SetAge(age int) { p.Age = age }

type Ager interface {
	SetAge(int)
}

type Employee struct {
	Person
	ID string
}

func (e Employee) Work() string { return e.Name + " is working" }

func methodNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumMethod())
	for i := 0; i < t.NumMethod(); i++ {
		names = append(names, t.Method(i).Name)
	}
	return names
}

func main() {
	valueType := reflect.TypeFor[Person]()
	ptrType := reflect.TypeFor[*Person]()

	fmt.Println("--- Person vs *Person ---")
	fmt.Println("All Person methods use pointer receivers")
	fmt.Println("Core rule: value receiver -> T and *T; pointer receiver -> *T only")
	fmt.Printf("Person  methods: %v\n", methodNames(valueType))
	fmt.Printf("*Person methods: %v\n", methodNames(ptrType))

	_, valueHasSetAge := valueType.MethodByName("SetAge")
	_, ptrHasSetAge := ptrType.MethodByName("SetAge")
	fmt.Printf("SetAge: Person=%v  *Person=%v (pointer receiver only)\n", valueHasSetAge, ptrHasSetAge)

	agerType := reflect.TypeFor[Ager]()
	fmt.Printf("Person implements Ager:  %v\n", valueType.Implements(agerType))
	fmt.Printf("*Person implements Ager: %v\n", ptrType.Implements(agerType))

	fmt.Println("\n--- Promoted methods on embedded struct ---")
	employeeType := reflect.TypeFor[Employee]()
	employeePtrType := reflect.TypeFor[*Employee]()
	fmt.Printf("Employee  methods: %v\n", methodNames(employeeType))
	fmt.Printf("*Employee methods: %v\n", methodNames(employeePtrType))

	fmt.Println("\n--- Receiver mutation behavior ---")
	p := Person{Name: "Ada", Age: 30}
	p.Birthday()
	fmt.Printf("after Birthday(): Age=%d (pointer receiver mutated original)\n", p.Age)
	p.SetAge(32)
	fmt.Printf("after SetAge(32): Age=%d (pointer receiver mutated original)\n", p.Age)
}
