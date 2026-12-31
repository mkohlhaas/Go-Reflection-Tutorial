// Lesson 12: Creating Types at Runtime
//
// Goal: Build new types and values dynamically with reflect.
//
// Key operations:
//   - reflect.Zero(t) — zero value of type t
//   - reflect.New(t) — pointer to zero value
//   - reflect.SliceOf, reflect.ArrayOf, reflect.PointerTo, reflect.MapOf,
//     reflect.FuncOf, reflect.ChanOf — compose types
//   - reflect.StructOf with reflect.StructField — build structs (incl. tags,
//     anonymous fields, exported/unexported)
//
// Run: make run-12-creating-types

package main

import (
	"fmt"
	"reflect"
)

func main() {
	// ------------------------------------------------------------------
	// 1. Zero and New
	// ------------------------------------------------------------------
	fmt.Println("--- reflect.Zero / reflect.New ---")

	zeroInt := reflect.Zero(reflect.TypeFor[int]())
	fmt.Printf("Zero(int) = %v\n", zeroInt.Interface()) // 0

	zeroStr := reflect.Zero(reflect.TypeFor[string]())
	fmt.Printf("Zero(string) = %q\n", zeroStr.Interface()) // ""

	newInt := reflect.New(reflect.TypeFor[int]()) // *int
	newInt.Elem().SetInt(7)
	fmt.Printf("New(int).Elem() = %v\n", newInt.Elem().Interface()) // 7

	// ------------------------------------------------------------------
	// 2. Compose types: SliceOf, ArrayOf, PointerTo, MapOf, FuncOf, ChanOf
	// ------------------------------------------------------------------
	fmt.Println("\n--- Type composition ---")

	intType := reflect.TypeFor[int]()
	stringType := reflect.TypeFor[string]()

	sliceType := reflect.SliceOf(intType)
	fmt.Printf("SliceOf(int) = %v\n", sliceType) // []int

	arrType := reflect.ArrayOf(4, intType)
	fmt.Printf("ArrayOf(4, int) = %v\n", arrType) // [4]int

	ptrType := reflect.PointerTo(stringType)
	fmt.Printf("PointerTo(string) = %v\n", ptrType) // *string

	mapType := reflect.MapOf(stringType, intType)
	fmt.Printf("MapOf(string, int) = %v\n", mapType) // map[string]int

	funcType := reflect.FuncOf(
		[]reflect.Type{intType, intType}, // in
		[]reflect.Type{intType},          // out
		false,                            // variadic
	)
	fmt.Printf("FuncOf(int, int) int = %v\n", funcType) // func(int, int) int

	chanType := reflect.ChanOf(reflect.BothDir, intType)
	fmt.Printf("ChanOf(BothDir, int) = %v\n", chanType) // chan int

	// Create values of these types
	sl := reflect.MakeSlice(sliceType, 2, 2)
	sl.Index(0).SetInt(1)
	sl.Index(1).SetInt(2)
	fmt.Printf("Made slice: %v\n", sl.Interface()) // [1 2]

	mp := reflect.MakeMap(mapType)
	mp.SetMapIndex(reflect.ValueOf("one"), reflect.ValueOf(1))
	fmt.Printf("Made map: %v\n", mp.Interface()) // map[one:1]

	// ------------------------------------------------------------------
	// 3. StructOf — build a struct type at runtime
	// ------------------------------------------------------------------
	fmt.Println("\n--- reflect.StructOf ---")

	// Define fields: name, type, tag, anonymous, exported
	dynStructType := reflect.StructOf([]reflect.StructField{
		{
			Name:    "ID",
			Type:    intType,
			Tag:     `json:"id"`,
			PkgPath: "", // empty => exported
		},
		{
			Name:    "Name",
			Type:    stringType,
			Tag:     `json:"name"`,
			PkgPath: "", // exported
		},
		{
			Name:    "secret",
			Type:    stringType,
			Tag:     `json:"-"`,
			PkgPath: "github.com/schmidh/go-reflection-tutorial", // non-empty import path => unexported
		},
		{
			Name:      "Embedded",
			Type:      reflect.TypeFor[struct{ X int }](),
			Anonymous: true,
			PkgPath:   "", // exported
		},
	})

	// Create a value of this dynamic struct type
	dynVal := reflect.New(dynStructType).Elem()
	dynVal.FieldByName("ID").SetInt(42)
	dynVal.FieldByName("Name").SetString("dynamic")

	// Access the embedded (anonymous) field
	embedded := dynVal.FieldByName("Embedded")
	embedded.FieldByName("X").SetInt(99)

	fmt.Printf("Dynamic struct: %+v\n", dynVal.Interface()) // {ID:42 Name:dynamic secret: Embedded:{X:99}}
	fmt.Printf("ID=%d  Name=%q  Embedded.X=%d\n",           // ID=42  Name="dynamic"  Embedded.X=99
		dynVal.FieldByName("ID").Int(),
		dynVal.FieldByName("Name").String(),
		embedded.FieldByName("X").Int(),
	)

	// Read tags off the dynamic type
	dynType := dynVal.Type()
	f, _ := dynType.FieldByName("Name")
	fmt.Printf("Name field tag: %q\n", f.Tag.Get("json")) // "name"

	// Unexported field check
	fSec, _ := dynType.FieldByName("secret")
	fmt.Printf("secret field exported? %v (PkgPath=%q)\n",
		fSec.PkgPath == "", fSec.PkgPath) // false (PkgPath="github.com/schmidh/go-reflection-tutorial")

	// ------------------------------------------------------------------
	// 4. Build a FuncOf value with MakeFunc
	// ------------------------------------------------------------------
	fmt.Println("\n--- FuncOf + MakeFunc ---")

	// type Op func(int, int) int
	opType := reflect.FuncOf([]reflect.Type{intType, intType}, []reflect.Type{intType}, false)
	mul := reflect.MakeFunc(opType, func(args []reflect.Value) []reflect.Value {
		a := int(args[0].Int())
		b := int(args[1].Int())
		return []reflect.Value{reflect.ValueOf(a * b)}
	})
	fmt.Printf("mul(6, 7) = %v\n", mul.Call([]reflect.Value{reflect.ValueOf(6), reflect.ValueOf(7)})[0].Interface()) // 42

	// ------------------------------------------------------------------
	// 5. Practical use: a tiny generic "new T" helper
	// ------------------------------------------------------------------
	fmt.Println("\n--- Generic NewOf helper ---")
	obj := NewOf(Config{})
	fmt.Printf("NewOf(Config{}) = %+v\n", obj) // {Host: Port:0}
}

// Config is used by the NewOf helper below.
type Config struct {
	Host string
	Port int
}

// NewOf allocates a new zero value of the type of example and returns it
// as an any. This is reflection-based "new T".
func NewOf(example any) any {
	t := reflect.TypeOf(example)
	return reflect.New(t).Elem().Interface()
}
