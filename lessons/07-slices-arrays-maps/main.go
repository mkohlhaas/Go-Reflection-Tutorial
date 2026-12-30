// Lesson 7: Slices, Arrays, and Maps
//
// Goal: Create and manipulate slices, arrays, and maps via reflection.
//
// Key operations:
//   - Slices: Len, Cap, Index, SetIndex, Append, Copy, Slice (re-slicing)
//   - Arrays: Len, Index, SetIndex (fixed size)
//   - Maps: MakeMap, MapKeys, MapIndex, SetMapIndex (zero Value deletes key)
//
// Run: make run-07-slices-arrays-maps

package main

import (
	"fmt"
	"reflect"
)

func main() {
	// ------------------------------------------------------------------
	// 1. Slices
	// ------------------------------------------------------------------
	fmt.Println("--- Slices ---")

	// Create a slice at runtime: []int
	slType := reflect.SliceOf(reflect.TypeFor[int]())
	sl := reflect.MakeSlice(slType, 3, 5) // len=3, cap=5
	fmt.Printf("MakeSlice: len=%d cap=%d\n", sl.Len(), sl.Cap())

	// Set elements (the slice Value itself isn't settable, but its elements are)
	sl.Index(0).SetInt(10)
	sl.Index(1).SetInt(20)
	sl.Index(2).SetInt(30)
	fmt.Printf("After SetIndex: %v\n", sl.Interface())

	// Read elements
	fmt.Printf("sl[1] = %v\n", sl.Index(1).Interface())

	// Append
	sl = reflect.Append(sl, reflect.ValueOf(40))
	sl = reflect.AppendSlice(sl, reflect.ValueOf([]int{50, 60}))
	fmt.Printf("After Append: len=%d cap=%d  values=%v\n", sl.Len(), sl.Cap(), sl.Interface())

	// Copy
	dst := reflect.MakeSlice(slType, 4, 4)
	n := reflect.Copy(dst, sl)
	fmt.Printf("Copy copied %d elements: %v\n", n, dst.Interface())

	// Re-slicing: sl[1:3]
	resliced := sl.Slice(1, 3)
	fmt.Printf("sl.Slice(1,3) = %v\n", resliced.Interface())

	// ------------------------------------------------------------------
	// 2. Arrays
	// ------------------------------------------------------------------
	fmt.Println("\n--- Arrays ---")
	arrType := reflect.ArrayOf(3, reflect.TypeFor[int]())
	// reflect.New(arrType) gives * [3]int; .Elem() gives the array (settable)
	arr := reflect.New(arrType).Elem()
	arr.Index(0).SetInt(1)
	arr.Index(1).SetInt(2)
	arr.Index(2).SetInt(3)
	fmt.Printf("Array: %v  Len=%d\n", arr.Interface(), arr.Len())

	// Arrays are fixed size — no Append
	fmt.Printf("arr.Len() = %d\n", arr.Len())

	// ------------------------------------------------------------------
	// 3. Maps
	// ------------------------------------------------------------------
	fmt.Println("\n--- Maps ---")

	mpType := reflect.MapOf(reflect.TypeFor[string](), reflect.TypeFor[int]())
	mp := reflect.MakeMap(mpType)

	// Set entries: SetMapIndex(key, value)
	mp.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(1))
	mp.SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(2))
	mp.SetMapIndex(reflect.ValueOf("c"), reflect.ValueOf(3))
	fmt.Printf("Map after inserts: %v\n", mp.Interface())

	// Read: MapIndex returns a Value
	val := mp.MapIndex(reflect.ValueOf("b"))
	fmt.Printf("mp[\"b\"] = %v\n", val.Interface())

	// MapKeys
	keys := mp.MapKeys()
	fmt.Printf("Keys: %v\n", keys)

	// Existence test: missing key returns the zero Value (IsValid() == false)
	zv := mp.MapIndex(reflect.ValueOf("zzz"))
	fmt.Printf("mp[\"zzz\"] IsValid = %v (missing key -> invalid Value)\n", zv.IsValid())

	// Delete: set the key to the zero Value
	mp.SetMapIndex(reflect.ValueOf("a"), reflect.Value{})
	fmt.Printf("Map after deleting 'a': %v\n", mp.Interface())

	// ------------------------------------------------------------------
	// 4. Map iteration order is random (like Go maps)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Map iteration ---")
	mp3 := reflect.MakeMap(mpType)
	for i := 0; i < 5; i++ {
		k := reflect.ValueOf(fmt.Sprintf("k%d", i))
		mp3.SetMapIndex(k, reflect.ValueOf(i))
	}
	for _, k := range mp3.MapKeys() {
		fmt.Printf("  %s = %v\n", k, mp3.MapIndex(k))
	}

	fmt.Println("\nDone — see lessons/08-pointers for pointer reflection")
}
