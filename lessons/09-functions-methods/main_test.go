package main

import "testing"

func TestInvoke(t *testing.T) {
	if got := Invoke(func(a, b int) int { return a + b }, 2, 3); got != 5 {
		t.Fatalf("Invoke(add, 2, 3) = %v, want 5", got)
	}

	if got := Invoke(Sum, 1, 2, 3, 4); got != 10 {
		t.Fatalf("Invoke(Sum, 1, 2, 3, 4) = %v, want 10", got)
	}

	if got := Invoke(func() {}); got != nil {
		t.Fatalf("Invoke(no results) = %v, want nil", got)
	}

	if !panics(func() { Invoke(42) }) {
		t.Fatal("Invoke(42) did not panic")
	}
	var nilFunc func()
	if !panics(func() { Invoke(nilFunc) }) {
		t.Fatal("Invoke(nil func) did not panic")
	}
	if !panics(func() { Invoke(func(int) {}, "wrong type") }) {
		t.Fatal("Invoke with wrong argument type did not panic")
	}
}

func TestInvokeVariadicWithSliceNeedsCallSlice(t *testing.T) {
	// Invoke uses Call and expects variadic arguments individually.
	if !panics(func() { Invoke(Sum, []int{1, 2, 3}) }) {
		t.Fatal("Invoke accepted a slice for a variadic parameter")
	}

	if got := Invoke(Sum, 1, 2, 3); got != 6 {
		t.Fatalf("Invoke(Sum, 1, 2, 3) = %v, want 6", got)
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
