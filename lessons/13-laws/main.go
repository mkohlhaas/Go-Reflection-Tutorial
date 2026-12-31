// Lesson 13: The Three Laws of Reflection
//
// Goal: Internalize the mental model from the official Go blog post
// "The Laws of Reflection" (https://go.blog/laws-of-reflection).
//
// The three laws:
//
//   1. Reflection goes from interface value -> reflection object -> interface value.
//   2. To modify a reflection object, the value must be settable.
//   3. To modify a struct field, the field must be exported AND its parent
//      must be settable.
//
// This lesson walks through each law with "works / fails / why" examples.
//
// Run: make run-13-laws

package main

import (
	"fmt"
	"reflect"
)

type Point struct {
	X int
	Y int
}

func main() {
	// ==================================================================
	// LAW 1: Reflection goes from interface value -> reflection object -> interface value
	// ==================================================================
	fmt.Println("=== Law 1: interface <-> reflection <-> interface ===")

	// Step A: any value -> reflection object
	var x any = 3.14
	v := reflect.ValueOf(x) // reflection object (reflect.Value)
	t := reflect.TypeOf(x)  // reflection object (reflect.Type)
	fmt.Printf("A: any %v -> Value %v (kind %v), Type %v\n", x, v, v.Kind(), t)

	// Step B: reflection object -> any value
	back := v.Interface() // back to any
	fmt.Printf("B: Value %v -> any %v (type %T)\n", v, back, back)

	// Type assertion to get concrete type back
	f := back.(float64)
	fmt.Printf("C: type assert -> %v (float64)\n", f)

	// ==================================================================
	// LAW 2: To modify a reflection object, the value must be settable
	// ==================================================================
	fmt.Println("\n=== Law 2: Settability ===")

	// FAILS: reflect.ValueOf(n) is not addressable, so not settable
	n := 10
	vn := reflect.ValueOf(n)
	fmt.Printf("vn.CanSet() = %v (reflect.ValueOf(n) is NOT settable)\n", vn.CanSet())
	// vn.SetInt(99) // PANIC

	// WORKS: reflect.ValueOf(&n).Elem() is settable
	vnPtr := reflect.ValueOf(&n).Elem()
	fmt.Printf("vnPtr.CanSet() = %v\n", vnPtr.CanSet())
	vnPtr.SetInt(99)
	fmt.Printf("n after SetInt = %d\n", n) // 99

	// Why? Settability is about whether we can write back through the
	// reflection object to the original storage. Settable values are addressable
	// (e.g. slice elements, fields reached through a pointer); map elements
	// from MapIndex are neither addressable nor settable — use SetMapIndex.

	// ==================================================================
	// LAW 3: Struct field must be exported AND parent must be settable
	// ==================================================================
	fmt.Println("\n=== Law 3: Exported + settable parent ===")

	p := Point{X: 1, Y: 2}

	// Case A: Parent is NOT settable (value, not pointer) -> field not settable
	vp := reflect.ValueOf(p) // NOT addressable
	vX := vp.FieldByName("X")
	fmt.Printf("Case A (value parent): X.CanSet=%v  X.CanInterface=%v\n", vX.CanSet(), vX.CanInterface()) // X.CanSet=false  X.CanInterface=true
	// vX.SetInt(99) // ⚠️ PANIC

	// Case B: Parent IS settable (pointer) -> field IS settable (exported)
	vpPtr := reflect.ValueOf(&p).Elem()
	vX2 := vpPtr.FieldByName("X")
	fmt.Printf("Case B (ptr parent): X.CanSet=%v  X.CanInterface=%v\n", vX2.CanSet(), vX2.CanInterface()) // X.CanSet=true  X.CanInterface=true
	vX2.SetInt(100)
	fmt.Printf("p.X after set = %d\n", p.X) // 100

	// Case C: Field is unexported -> not settable even if parent is settable
	type Unexported struct {
		Visible int
		hidden  int
	}
	u := Unexported{Visible: 1, hidden: 2}
	vu := reflect.ValueOf(&u).Elem()                                                          // parent is settable (pointer)
	vVis := vu.FieldByName("Visible")                                                         // settable
	vHid := vu.FieldByName("hidden")                                                          // not settable
	fmt.Printf("Case C: Visible.CanSet=%v  hidden.CanSet=%v\n", vVis.CanSet(), vHid.CanSet()) // Visible.CanSet=true  hidden.CanSet=false
	vVis.SetInt(50)
	fmt.Printf("u.Visible after set = %d\n", u.Visible) // 50
	// vHid.SetInt(99) // ⚠️ PANIC: unexported field

	// ==================================================================
	// Putting it all together: a safe "set field by name" helper
	// ==================================================================
	fmt.Println("\n=== Safe set-field-by-name helper ===")

	type Person struct {
		Name string
		Age  int
		note string
	}
	me := Person{Name: "Ada", Age: 30, note: "hidden note"}

	err := SetFieldByName(&me, "Name", "Grace")
	fmt.Printf("SetFieldByName(&me, Name, Grace): err=%v\n", err) // err=<nil>
	fmt.Printf("me.Name = %q\n", me.Name)                         // "Grace"

	err = SetFieldByName(&me, "Age", 31)
	fmt.Printf("SetFieldByName(&me, Age, 31): err=%v\n", err) // err=<nil>
	fmt.Printf("me.Age = %d\n", me.Age)                       // 31

	err = SetFieldByName(&me, "note", "secret")
	fmt.Printf("SetFieldByName(&me, note, secret): err=%v (unexported)\n", err) // err=field "note" is not settable

	err = SetFieldByName(&me, "Name", nil)
	fmt.Printf("SetFieldByName(&me, Name, nil): err=%v (nil value)\n", err) // err=value must not be nil

	err = SetFieldByName(me, "Name", "nope")                                   // not a pointer -> not settable
	fmt.Printf("SetFieldByName(me, Name, nope): err=%v (not settable)\n", err) // err=obj must be a non-nil pointer
}

// SetFieldByName sets an exported field of a struct (pointer required) by name.
// Returns an error if the struct isn't settable, the field doesn't exist, the
// field is unexported, or the value type doesn't match.
func SetFieldByName(obj any, name string, value any) error {
	v := reflect.ValueOf(obj)
	// Must be a pointer to a settable struct
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("obj must be a non-nil pointer, got %T", obj)
	}
	v = v.Elem() // deref pointer
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("obj must point to a struct, got %T", obj)
	}
	if !v.CanSet() {
		return fmt.Errorf("value is not settable")
	}

	field := v.FieldByName(name)
	if !field.IsValid() {
		return fmt.Errorf("field %q not found", name)
	}
	if !field.CanSet() {
		return fmt.Errorf("field %q is not settable (unexported or parent not settable)", name)
	}

	val := reflect.ValueOf(value)
	if !val.IsValid() {
		return fmt.Errorf("value must not be nil")
	}
	if !val.Type().AssignableTo(field.Type()) {
		return fmt.Errorf("value of type %v not assignable to field %q of type %v",
			val.Type(), name, field.Type())
	}
	field.Set(val)
	return nil
}
