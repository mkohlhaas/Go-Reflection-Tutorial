package main

import (
	"reflect"
	"testing"
)

func TestIsNil(t *testing.T) {
	cases := []struct {
		name string
		val  any
		want bool
	}{
		{"untyped nil", nil, true},
		{"typed nil pointer", (*int)(nil), true},
		{"typed nil slice", ([]int)(nil), true},
		{"typed nil map", (map[string]int)(nil), true},
		{"typed nil func", (func())(nil), true},
		{"typed nil chan", (chan int)(nil), true},
		{"non-nil int", 42, false},
		{"non-nil string", "hello", false},
		{"non-nil slice", []int{1, 2, 3}, false},
		{"non-nil pointer", new(int), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isNil(tc.val); got != tc.want {
				t.Fatalf("isNil(%#v) = %v, want %v", tc.val, got, tc.want)
			}
		})
	}
}

func TestNilReflectionSemantics(t *testing.T) {
	if got := reflect.TypeOf(nil); got != nil {
		t.Fatalf("reflect.TypeOf(nil) = %v, want nil", got)
	}
	if v := reflect.ValueOf(nil); v.IsValid() {
		t.Fatal("reflect.ValueOf(nil).IsValid() = true, want false")
	}

	var p *int
	var typedNil any = p
	if typedNil == nil {
		t.Fatal("typed nil interface compared equal to nil")
	}
	ptrType := reflect.TypeOf((*int)(nil))
	if got := reflect.TypeOf(typedNil); got != ptrType {
		t.Fatalf("reflect.TypeOf(typedNil) = %v, want %v", got, ptrType)
	}
	v := reflect.ValueOf(typedNil)
	if !v.IsValid() || v.Kind() != reflect.Pointer || !v.IsNil() {
		t.Fatalf("typed nil Value = {valid:%v kind:%v nil:%v}, want {true Pointer true}",
			v.IsValid(), v.Kind(), v.IsNil())
	}

	// A non-nillable value is valid, but IsNil must panic.
	nv := reflect.ValueOf(0)
	if !nv.IsValid() {
		t.Fatal("reflect.ValueOf(0).IsValid() = false, want true")
	}
	if !panics(func() { nv.IsNil() }) {
		t.Fatal("IsNil on int value did not panic")
	}
}

func TestNilTypeMethodsPanic(t *testing.T) {
	tp := reflect.TypeOf(nil)
	if !panics(func() { tp.Kind() }) {
		t.Fatal("Kind on nil reflect.Type did not panic")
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
