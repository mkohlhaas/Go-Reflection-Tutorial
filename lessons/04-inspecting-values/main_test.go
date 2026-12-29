package main

import (
	"reflect"
	"testing"
)

func TestInvalidValueBehavior(t *testing.T) {
	var zero reflect.Value
	if zero.IsValid() {
		t.Fatal("zero Value.IsValid() = true, want false")
	}
	if got := zero.Kind(); got != reflect.Invalid {
		t.Fatalf("zero Value.Kind() = %v, want reflect.Invalid", got)
	}
	if !panics(func() { zero.Type() }) {
		t.Fatal("zero Value.Type() did not panic")
	}
	if !panics(func() { zero.Interface() }) {
		t.Fatal("zero Value.Interface() did not panic")
	}
	if !panics(func() { zero.IsNil() }) {
		t.Fatal("zero Value.IsNil() did not panic")
	}
}

func TestValidValueAccessors(t *testing.T) {
	v := reflect.ValueOf(42)
	if !v.IsValid() {
		t.Fatal("ValueOf(42).IsValid() = false, want true")
	}
	if v.Kind() != reflect.Int || v.Int() != 42 {
		t.Fatalf("Value = %v (kind %v), want int 42", v, v.Kind())
	}
	if got := v.Interface().(int); got != 42 {
		t.Fatalf("Interface() = %d, want 42", got)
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
