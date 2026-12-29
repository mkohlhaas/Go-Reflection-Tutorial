package main

import (
	"reflect"
	"testing"
)

func TestMapElementIsNotSettable(t *testing.T) {
	mp := map[string]int{"a": 1}
	vmp := reflect.ValueOf(&mp).Elem() // addressable map Value

	elem := vmp.MapIndex(reflect.ValueOf("a"))
	if !elem.IsValid() || elem.Int() != 1 {
		t.Fatalf("MapIndex(\"a\") = %v, want 1", elem)
	}
	if elem.CanSet() {
		t.Fatal("MapIndex result CanSet() = true, want false")
	}
	if elem.CanAddr() {
		t.Fatal("MapIndex result CanAddr() = true, want false")
	}

	// The correct way to mutate a map through reflection.
	vmp.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(42))
	if mp["a"] != 42 {
		t.Fatalf("mp[\"a\"] = %d after SetMapIndex, want 42", mp["a"])
	}
}

func TestSettabilityOfValuesAndContainers(t *testing.T) {
	x := 10
	if reflect.ValueOf(x).CanSet() {
		t.Fatal("ValueOf(x).CanSet() = true, want false")
	}
	vx := reflect.ValueOf(&x).Elem()
	if !vx.CanSet() {
		t.Fatal("ValueOf(&x).Elem().CanSet() = false, want true")
	}
	vx.SetInt(20)
	if x != 20 {
		t.Fatalf("x = %d after SetInt, want 20", x)
	}

	sl := []int{1, 2, 3}
	vsl := reflect.ValueOf(sl)
	if vsl.CanSet() {
		t.Fatal("ValueOf(slice).CanSet() = true, want false")
	}
	if !vsl.Index(0).CanSet() {
		t.Fatal("ValueOf(slice).Index(0).CanSet() = false, want true")
	}
	vsl.Index(0).SetInt(99)
	if sl[0] != 99 {
		t.Fatalf("sl[0] = %d after SetInt, want 99", sl[0])
	}

	made := reflect.MakeSlice(reflect.TypeOf([]int(nil)), 2, 2)
	if made.CanSet() {
		t.Fatal("MakeSlice result CanSet() = true, want false")
	}
	if !made.Index(0).CanSet() {
		t.Fatal("MakeSlice result Index(0).CanSet() = false, want true")
	}
	made.Index(0).SetInt(7)
	if made.Index(0).Int() != 7 {
		t.Fatalf("made[0] = %d, want 7", made.Index(0).Int())
	}

	mm := reflect.MakeMap(reflect.TypeOf(map[string]int(nil)))
	if mm.CanSet() {
		t.Fatal("MakeMap result CanSet() = true, want false")
	}
	mm.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(5))
	if got := mm.MapIndex(reflect.ValueOf("k")).Int(); got != 5 {
		t.Fatalf("mm[\"k\"] = %d, want 5", got)
	}
}
