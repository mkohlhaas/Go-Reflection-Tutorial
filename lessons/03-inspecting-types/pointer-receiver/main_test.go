package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestValueAndPointerReceiverMethodSets(t *testing.T) {
	valueType := reflect.TypeFor[Person]()
	ptrType := reflect.TypeFor[*Person]()

	if got, want := methodNames(valueType), []string{"Birthday", "Greet"}; !slices.Equal(got, want) {
		t.Fatalf("Person methods = %v, want %v", got, want)
	}
	if got, want := methodNames(ptrType), []string{"Birthday", "Greet", "SetAge"}; !slices.Equal(got, want) {
		t.Fatalf("*Person methods = %v, want %v", got, want)
	}
	if _, ok := valueType.MethodByName("SetAge"); ok {
		t.Fatal("Person.MethodByName(\"SetAge\") found, want false (pointer receiver)")
	}
	if _, ok := ptrType.MethodByName("SetAge"); !ok {
		t.Fatal("*Person.MethodByName(\"SetAge\") not found")
	}

	agerType := reflect.TypeFor[Ager]()
	if valueType.Implements(agerType) {
		t.Fatal("Person implements Ager, want false (pointer receiver)")
	}
	if !ptrType.Implements(agerType) {
		t.Fatal("*Person does not implement Ager, want true")
	}
}

func TestPromotedMethodsOnEmbeddedStruct(t *testing.T) {
	employeeType := reflect.TypeFor[Employee]()
	employeePtrType := reflect.TypeFor[*Employee]()

	if got, want := methodNames(employeeType), []string{"Birthday", "Greet", "Work"}; !slices.Equal(got, want) {
		t.Fatalf("Employee methods = %v, want %v", got, want)
	}
	if got, want := methodNames(employeePtrType), []string{"Birthday", "Greet", "SetAge", "Work"}; !slices.Equal(got, want) {
		t.Fatalf("*Employee methods = %v, want %v", got, want)
	}
}
