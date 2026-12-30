// Lesson 4 extra: Value vs Pointer Receiver Method Sets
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

func (p *Person) Greet() string { return "Hi, I'm " + p.Name }
func (p *Person) Birthday()     { p.Age++ } // pointer receiver: mutates the original

type Employee struct {
	Person
	ID string
}

func (e Employee) Work() string { return e.Name + " is working" }

func methodNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumMethod())
	for method := range t.Methods() {
		names = append(names, method.Name)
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
	fmt.Printf("SetAge: Person=%v  *Person=%v (pointer receiver only)\n", valueHasSetAge, ptrHasSetAge) // false, true

	fmt.Println("\n--- Promoted methods on embedded struct ---")
	employeeType := reflect.TypeFor[Employee]()
	employeePtrType := reflect.TypeFor[*Employee]()
	fmt.Printf("Employee  methods: %v\n", methodNames(employeeType))    // Work
	fmt.Printf("*Employee methods: %v\n", methodNames(employeePtrType)) // Birthday Greet Work

	fmt.Println("\n--- Receiver mutation behavior ---")
	p := Person{Name: "Ada", Age: 30}
	p.Birthday()
	fmt.Printf("after Birthday(): Age=%d\n", p.Age) // 31
}
