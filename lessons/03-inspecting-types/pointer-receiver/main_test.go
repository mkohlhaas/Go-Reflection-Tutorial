package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestValueAndPointerReceiverMethodSets(t *testing.T) {
	valueType := reflect.TypeFor[Person]()
	ptrType := reflect.TypeFor[*Person]()

	if got, want := methodNames(valueType), []string{}; !slices.Equal(got, want) {
		t.Fatalf("Person methods = %v, want %v", got, want)
	}
	if got, want := methodNames(ptrType), []string{"Birthday", "Greet"}; !slices.Equal(got, want) {
		t.Fatalf("*Person methods = %v, want %v", got, want)
	}
	if _, ok := valueType.MethodByName("Greet"); ok {
		t.Fatal("Person.MethodByName(\"Greet\") found, want false (pointer receiver)")
	}
	if _, ok := ptrType.MethodByName("Greet"); !ok {
		t.Fatal("*Person.MethodByName(\"Greet\") not found")
	}
}

func TestPromotedMethodsOnEmbeddedStruct(t *testing.T) {
	employeeType := reflect.TypeFor[Employee]()
	employeePtrType := reflect.TypeFor[*Employee]()

	if got, want := methodNames(employeeType), []string{"Work"}; !slices.Equal(got, want) {
		t.Fatalf("Employee methods = %v, want %v", got, want)
	}
	if got, want := methodNames(employeePtrType), []string{"Birthday", "Greet", "Work"}; !slices.Equal(got, want) {
		t.Fatalf("*Employee methods = %v, want %v", got, want)
	}
}
