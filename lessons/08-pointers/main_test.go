package main

import (
	"reflect"
	"testing"
)

func TestNilPointerElemReturnsInvalidValue(t *testing.T) {
	var p *int
	v := reflect.ValueOf(p)
	if v.Kind() != reflect.Pointer || !v.IsNil() {
		t.Fatalf("nil *int Value = {kind:%v nil:%v}, want {Pointer true}", v.Kind(), v.IsNil())
	}

	elem := v.Elem() // returns an invalid Value, does not panic
	if elem.IsValid() {
		t.Fatal("Elem() on nil pointer is valid, want invalid")
	}
	if elem.Kind() != reflect.Invalid {
		t.Fatalf("Elem() on nil pointer Kind = %v, want Invalid", elem.Kind())
	}
}

func TestElemOnNonPointerPanics(t *testing.T) {
	v := reflect.ValueOf(42)
	if !panics(func() { v.Elem() }) {
		t.Fatal("Elem() on int Value did not panic")
	}
}

func TestNewElemAndAddr(t *testing.T) {
	ptr := reflect.New(reflect.TypeFor[int]())
	if ptr.Type() != reflect.TypeFor[*int]() {
		t.Fatalf("New(int) type = %v, want *int", ptr.Type())
	}
	if ptr.Elem().CanSet() == false {
		t.Fatal("New(int).Elem().CanSet() = false, want true")
	}
	ptr.Elem().SetInt(7)
	if got := ptr.Interface().(*int); *got != 7 {
		t.Fatalf("*ptr = %d, want 7", *got)
	}

	x := 5
	px := reflect.ValueOf(&x)
	if got := px.Elem().Int(); got != 5 {
		t.Fatalf("Elem().Int() = %d, want 5", got)
	}
	px.Elem().SetInt(6)
	if x != 6 {
		t.Fatalf("x = %d after SetInt, want 6", x)
	}
	if px.Elem().Addr().Pointer() != px.Pointer() {
		t.Fatal("Addr() and Pointer() report different addresses")
	}
}

func panics(fn func()) (panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	fn()
	return panicked
}
