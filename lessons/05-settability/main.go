// Lesson 5: Settability & Addressability
//
// Goal: Understand the #1 reflection confusion — when can you MODIFY a value?
//
// Key concepts:
//   - Settability: CanSet() reports whether a reflect.Value can be modified.
//   - Addressability: A value is addressable if we can take its address (&x).
//   - Only addressable values can be settable (with the exception of map elements,
//     which are settable but NOT addressable).
//
// The golden rule: to modify a value obtained via reflect.ValueOf(x), you must
// pass a POINTER: reflect.ValueOf(&x).Elem().
//
// Run: go run ./lessons/05-settability

package main

import (
	"fmt"
	"reflect"
)

type Config struct {
	Host string
	Port int
}

func main() {
	// ------------------------------------------------------------------
	// 1. The naive attempt FAILS (not settable)
	// ------------------------------------------------------------------
	fmt.Println("--- 1. Naive attempt (fails) ---")
	n := 42
	v := reflect.ValueOf(n)
	fmt.Printf("v.CanSet() = %v\n", v.CanSet()) // false
	// v.SetInt(100) // PANIC: reflect: reflect.Value.SetInt on unaddressable value

	// ------------------------------------------------------------------
	// 2. The correct way: pointer + Elem()
	// ------------------------------------------------------------------
	fmt.Println("\n--- 2. Pointer + Elem() ---")
	vp := reflect.ValueOf(&n)                     // pointer to n
	fmt.Printf("vp.Kind() = %v\n", vp.Kind())     // Ptr
	fmt.Printf("vp.CanSet() = %v\n", vp.CanSet()) // false (pointer itself isn't settable here)

	elem := vp.Elem()                                 // dereference: now we refer to n itself
	fmt.Printf("elem.Kind() = %v\n", elem.Kind())     // Int
	fmt.Printf("elem.CanSet() = %v\n", elem.CanSet()) // TRUE

	elem.SetInt(100)
	fmt.Printf("n after SetInt = %d\n", n) // 100

	// ------------------------------------------------------------------
	// 3. What makes a value addressable / settable?
	// ------------------------------------------------------------------
	fmt.Println("\n--- 3. Addressability examples ---")

	// (a) A struct value is NOT addressable when obtained via ValueOf(s)
	s := Config{Host: "localhost", Port: 8080}
	vs := reflect.ValueOf(s)
	vHost := vs.FieldByName("Host")
	fmt.Printf("Host field (from value): CanSet=%v\n", vHost.CanSet()) // false

	// (b) A struct obtained via pointer IS addressable
	vsp := reflect.ValueOf(&s)
	vHost2 := vsp.Elem().FieldByName("Host")
	fmt.Printf("Host field (from pointer): CanSet=%v\n", vHost2.CanSet()) // true
	vHost2.SetString("example.com")
	fmt.Printf("s.Host after set = %q\n", s.Host) // "example.com"

	// (c) Slice elements are addressable AND settable
	sl := []int{1, 2, 3}
	vsl := reflect.ValueOf(&sl).Elem()
	vIdx := vsl.Index(0)
	fmt.Printf("sl[0]: CanSet=%v\n", vIdx.CanSet()) // true
	vIdx.SetInt(99)
	fmt.Printf("sl after set = %v\n", sl) // [99 2 3]

	// (d) Map elements: the idiomatic way to mutate is SetMapIndex on the map Value
	mp := map[string]int{"a": 1}
	vmp := reflect.ValueOf(&mp).Elem() // addressable map
	vmp.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(42))
	fmt.Printf("mp after SetMapIndex = %v\n", mp) // map[a:42]

	// Map elements obtained via MapIndex are settable (when map is addressable)
	// but NOT addressable — you cannot take &mp["a"] in Go, and Addr() panics.
	vMapElem := vmp.MapIndex(reflect.ValueOf("a"))
	fmt.Printf("map[\"a\"]: CanSet=%v  CanAddr=%v\n", vMapElem.CanSet(), vMapElem.CanAddr())

	// (e) Map elements are NOT addressable — taking address of map element is illegal in Go
	fmt.Printf("map element addressable: %v (map elements are never addressable)\n", false)

	// ------------------------------------------------------------------
	// 4. SetX methods (SetInt, SetString, SetBool, SetBytes, SetFloat, etc.)
	// ------------------------------------------------------------------
	fmt.Println("\n--- 4. SetX methods ---")
	pi := 3.14
	vpi := reflect.ValueOf(&pi).Elem()
	vpi.SetFloat(2.718)
	fmt.Printf("pi = %v\n", pi)

	ps := "old"
	vps := reflect.ValueOf(&ps).Elem()
	vps.SetString("new")
	fmt.Printf("s = %q\n", ps)

	pb := false
	vpb := reflect.ValueOf(&pb).Elem()
	vpb.SetBool(true)
	fmt.Printf("b = %v\n", pb)

	// ------------------------------------------------------------------
	// 5. Set() — generic setter (must match types exactly)
	// ------------------------------------------------------------------
	fmt.Println("\n--- 5. Generic Set() ---")
	x := 10
	vx := reflect.ValueOf(&x).Elem()
	newVal := reflect.ValueOf(99)
	vx.Set(newVal)
	fmt.Printf("x = %d\n", x)

	// Type mismatch panics:
	// vx.Set(reflect.ValueOf("not an int")) // PANIC

	// ------------------------------------------------------------------
	// 6. Settable chain requirement (the "parent must be settable" rule)
	// ------------------------------------------------------------------
	fmt.Println("\n--- 6. Settable chain ---")
	// To set a nested field, EVERY step in the chain must be settable.
	type Outer struct {
		Inner Config
	}
	out := Outer{Inner: Config{Host: "old"}}

	// Path 1: through pointer to Outer -> works
	vOut := reflect.ValueOf(&out)
	vInner := vOut.Elem().FieldByName("Inner") // settable (parent is settable)
	vHost3 := vInner.FieldByName("Host")       // settable (parent Inner is settable)
	vHost3.SetString("new-host")
	fmt.Printf("out.Inner.Host = %q\n", out.Inner.Host)

	// Path 2: value (not pointer) -> Field is NOT settable
	out2 := Outer{Inner: Config{Host: "old"}}
	vOut2 := reflect.ValueOf(out2) // not addressable
	vInner2 := vOut2.FieldByName("Inner")
	fmt.Printf("Inner field from value: CanSet=%v\n", vInner2.CanSet()) // false
	vHost4 := vInner2.FieldByName("Host")
	fmt.Printf("Host field from value chain: CanSet=%v\n", vHost4.CanSet()) // false

	// ------------------------------------------------------------------
	// 7. CanAddr — can we take the address of this Value?
	// ------------------------------------------------------------------
	fmt.Println("\n--- 7. CanAddr ---")
	y := 7
	vy := reflect.ValueOf(&y).Elem()
	fmt.Printf("vy.CanAddr() = %v\n", vy.CanAddr()) // true
	ptrToY := vy.Addr()                             // reflect.Value of *int
	fmt.Printf("ptrToY.Type() = %v\n", ptrToY.Type())

	// ------------------------------------------------------------------
	// 8. Common pitfall: setting a local copy
	// ------------------------------------------------------------------
	fmt.Println("\n--- 8. Value receiver pitfall ---")
	c := Config{Host: "orig"}
	// Pass by value: reflection sees a COPY. Mutating it won't affect c.
	func(cfg Config) {
		vc := reflect.ValueOf(&cfg).Elem()
		vc.FieldByName("Host").SetString("copy-only")
		fmt.Printf("  inside func: %q\n", cfg.Host)
	}(c)
	fmt.Printf("  after func:  %q\n", c.Host) // still "orig"

	fmt.Println("\nDone — see lessons/06-slices-arrays-maps for collection types")
}
