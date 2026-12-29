package main

import (
	"reflect"
	"testing"
)

func TestTypeBasics(t *testing.T) {
	intType := reflect.TypeOf(42)
	if intType.Kind() != reflect.Int {
		t.Fatalf("Kind = %v, want int", intType.Kind())
	}
	if intType.Name() != "int" {
		t.Fatalf("Name = %q, want %q", intType.Name(), "int")
	}
	if intType.PkgPath() != "" {
		t.Fatalf("PkgPath = %q, want empty (predeclared type)", intType.PkgPath())
	}

	sliceType := reflect.TypeOf([]int{})
	if sliceType.Kind() != reflect.Slice || sliceType.Name() != "" {
		t.Fatalf("[]int Type = %v (kind %v, name %q), want unnamed slice",
			sliceType, sliceType.Kind(), sliceType.Name())
	}
}

func TestMethodSetsAndImplements(t *testing.T) {
	personType := reflect.TypeOf(Person{})
	if _, ok := personType.MethodByName("Greet"); !ok {
		t.Fatal("Person.MethodByName(\"Greet\") not found")
	}
	if personType.NumMethod() != 2 {
		t.Fatalf("Person has %d methods, want 2", personType.NumMethod())
	}

	type reader interface {
		Read([]byte) (int, error)
	}
	readerType := reflect.TypeOf((*reader)(nil)).Elem()

	if reflect.TypeOf(StringReader{}).Implements(readerType) {
		t.Fatal("StringReader implements reader, want false (pointer receiver)")
	}
	if !reflect.TypeOf(&StringReader{}).Implements(readerType) {
		t.Fatal("*StringReader does not implement reader, want true")
	}
}
