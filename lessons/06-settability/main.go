// Lesson 6: Settability & Addressability
//
// Goal: Understand the #1 reflection confusion — when can you MODIFY a value?
//
// Key concepts:
//   - Settability: CanSet() reports whether a reflect.Value can be modified.
//   - Addressability: A value is addressable if we can take its address (&x).
//   - Settable values must be addressable (e.g. struct fields via pointer, slice
//     elements). Map elements are NOT addressable and NOT settable via MapIndex —
//     mutate maps with SetMapIndex.
//
// The golden rule: to modify a value obtained via reflect.ValueOf(x), you must
// pass a POINTER: reflect.ValueOf(&x).Elem().
//
// Run: make run-06-settability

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
	// v.SetInt(100) // ⚠️ panics: reflect: reflect.Value.SetInt on unaddressable value

	// ------------------------------------------------------------------
	// 2. The correct way: pointer + Elem()
	// ------------------------------------------------------------------
	fmt.Println("\n--- 2. Pointer + Elem() ---")
	vp := reflect.ValueOf(&n)                     // pointer to n
	fmt.Printf("vp.Kind() = %v\n", vp.Kind())     // ptr
	fmt.Printf("vp.CanSet() = %v\n", vp.CanSet()) // false (pointer itself isn't settable here)

	elem := vp.Elem()                                 // dereference: now we refer to n itself
	fmt.Printf("elem.Kind() = %v\n", elem.Kind())     // int
	fmt.Printf("elem.CanSet() = %v\n", elem.CanSet()) // true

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
	// fmt.Printf("%v\n", vsp.Kind())        // ptr
	// fmt.Printf("%v\n", vsp.Elem().Kind()) // struct
	vHost2 := vsp.Elem().FieldByName("Host")
	// fmt.Printf("%v\n", vHost2.Kind())                                  // string
	fmt.Printf("Host field (from pointer): CanSet=%v\n", vHost2.CanSet()) // true
	vHost2.SetString("example.com")
	fmt.Printf("s.Host after set = %q\n", s.Host) // "example.com"

	// (c) Slice elements are addressable AND settable
	sl := []int{1, 2, 3}
	vsl := reflect.ValueOf(&sl).Elem()
	// fmt.Printf("%v\n", reflect.ValueOf(sl).Kind())  // slice
	// fmt.Printf("%v\n", reflect.ValueOf(&sl).Kind()) // ptr
	// fmt.Printf("%v\n", vsl.Kind())                  // slice
	fmt.Printf("%v\n", vsl) // [1 2 3]
	vIdx := vsl.Index(0)
	// fmt.Printf("%v\n", vIdx.Kind())                 // int
	// fmt.Printf("sl[0]: CanSet=%v\n", vIdx.CanSet()) // true
	vIdx.SetInt(99)
	fmt.Printf("sl after set = %v\n", sl) // [99 2 3]

	// (d) Map elements: MapIndex results are NOT settable and NOT addressable.
	//     Mutate maps with SetMapIndex instead.
	mp := map[string]int{"a": 1}
	vmp := reflect.ValueOf(&mp).Elem() // addressable map Value
	// fmt.Printf("%v\n", vmp.Kind())  // map
	vMapElem := vmp.MapIndex(reflect.ValueOf("a"))
	fmt.Printf("map[\"a\"] via MapIndex: CanSet=%v  CanAddr=%v (use SetMapIndex to mutate)\n",
		vMapElem.CanSet(), vMapElem.CanAddr()) // false, false
	vmp.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(42)) // have to use .SetMapIndex()
	fmt.Printf("mp after SetMapIndex = %v\n", mp)              // map[a:42]

	// ------------------------------------------------------------------
	// 4. SetX methods (SetInt, SetString, SetBool, SetBytes, SetFloat, etc.)
	// ------------------------------------------------------------------
	fmt.Println("\n--- 4. SetX methods ---")
	pi := 3.14
	vpi := reflect.ValueOf(&pi).Elem()
	vpi.SetFloat(2.718)
	fmt.Printf("pi = %v\n", pi) // 2.718

	ps := "old"
	vps := reflect.ValueOf(&ps).Elem()
	vps.SetString("new")
	fmt.Printf("s = %q\n", ps) // "new"

	pb := false
	vpb := reflect.ValueOf(&pb).Elem()
	vpb.SetBool(true)
	fmt.Printf("b = %v\n", pb) // true

	// ------------------------------------------------------------------
	// 5. Set() — generic setter (must match types exactly)
	// ------------------------------------------------------------------
	fmt.Println("\n--- 5. Generic Set() ---")
	x := 10
	vx := reflect.ValueOf(&x).Elem()
	newVal := reflect.ValueOf(99)
	vx.Set(newVal)
	fmt.Printf("x = %d\n", x) // 99

	// Type mismatch panics:
	// vx.Set(reflect.ValueOf("not an int")) // ⚠️ panics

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
	// fmt.Printf("%v\n", vOut.Elem().Kind())  // struct
	vInner := vOut.Elem().FieldByName("Inner") // settable (parent is settable)
	vHost3 := vInner.FieldByName("Host")       // settable (parent Inner is settable)
	vHost3.SetString("new-host")
	fmt.Printf("out.Inner.Host = %q\n", out.Inner.Host) // "new-host"

	// Path 2: value (not pointer) -> Field is NOT settable
	out2 := Outer{Inner: Config{Host: "old"}}
	vOut2 := reflect.ValueOf(out2) // not addressable (not a pointer)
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
	// fmt.Printf("%v\n", ptrToY.Kind())              // ptr
	// fmt.Printf("%v\n", ptrToY)                     // 0x2b6d70808068
	fmt.Printf("ptrToY.Type() = %v\n", ptrToY.Type()) // *int

	// ------------------------------------------------------------------
	// 8. Common pitfall: setting a local copy
	// ------------------------------------------------------------------
	fmt.Println("\n--- 8. Value receiver pitfall ---")
	c := Config{Host: "orig"}
	// Pass by value: reflection sees a COPY. Mutating it won't affect c.
	func(cfg Config) {
		vc := reflect.ValueOf(&cfg).Elem()
		vc.FieldByName("Host").SetString("copy-only")
		fmt.Printf("  inside func: %q\n", cfg.Host) // "copy-only"
	}(c)
	fmt.Printf("  after func:  %q\n", c.Host) // still "orig"
}
