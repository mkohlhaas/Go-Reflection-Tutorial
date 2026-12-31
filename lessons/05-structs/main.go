// Lesson 5: Structs Deep Dive
//
// Goal: Inspect struct fields, read struct tags, handle embedded/anonymous
// fields, and look up methods by name.
//
// Run: make run-05-structs

package main

import (
	"fmt"
	"reflect"
)

type Address struct {
	City    string `json:"city"  xml:"city"`
	Zip     string `json:"zip"   xml:"zip"`
	Country string `json:"country,omitempty"`
}

type Person struct {
	ID      int     `json:"id"      xml:"id"`
	Name    string  `json:"name"    xml:"name"`
	Email   string  `json:"email"   xml:"-"` // '-' means skip in JSON/XML
	Age     int     `json:"age"     xml:"age,omitempty"`
	Address Address `json:"address" xml:"address"`
	note    string  // unexported, no tag
}

func (p Person) Greet() string { return "Hello, " + p.Name }
func (p Person) SetAge(a int)  { p.Age = a } // note: value receiver, doesn't mutate original

func main() {
	// ------------------------------------------------------------------
	// 1. Basic field inspection
	// ------------------------------------------------------------------
	fmt.Println("--- Basic field inspection ---")
	p := Person{
		ID:      1,
		Name:    "Ada",
		Email:   "ada@example.com",
		Age:     30,
		Address: Address{City: "Paris", Zip: "75001", Country: "France"},
		note:    "secret",
	}

	tp := reflect.TypeFor[Person]()

	fmt.Printf("NumField = %d\n", tp.NumField()) // 6
	for i := range tp.NumField() {
		f := tp.Field(i)
		fmt.Printf("  Field %d: %-10s type=%-15s tag=%q\n", i, f.Name, f.Type, f.Tag)
	}

	// ------------------------------------------------------------------
	// 2. FieldByName and FieldByIndex
	// ------------------------------------------------------------------

	vp := reflect.ValueOf(p)

	fmt.Println("\n--- FieldByName / FieldByIndex ---")
	vName := vp.FieldByName("Name")
	fmt.Printf("FieldByName(\"Name\") = %v\n", vName.Interface()) // Ada

	// Nested fields:

	// Alternative 1: derive the index path instead of hardcoding field positions (most efficient alternative for known paths)
	addrField, _ := tp.FieldByName("Address")
	cityField, _ := addrField.Type.FieldByName("City")
	path := []int{addrField.Index[0], cityField.Index[0]}
	vCity := vp.FieldByIndex(path)
	fmt.Printf("FieldByIndex(%v) (Address.City) = %v\n", path, vCity.Interface()) // Paris

	// Alternative 2: Chained FieldByName (readable, multiple allocations)
	vCity2 := vp.FieldByName("Address").FieldByName("City")
	fmt.Printf("Chained FieldByName (Address.City) = %v\n", vCity2.Interface()) // Paris

	// Alternative 3: Chained Field with indices (if you know indices)
	// Address is field 4 (0-indexed), City is field 0 of Address
	vCity3 := vp.Field(4).Field(0)
	fmt.Printf("Chained Field(4).Field(0) (Address.City) = %v\n", vCity3.Interface()) // Paris

	// Alternative 4: Helper for dynamic/runtime paths (string-based)
	nestedField := func(v reflect.Value, names ...string) reflect.Value {
		for _, n := range names {
			v = v.FieldByName(n)
			if !v.IsValid() {
				break
			}
		}
		return v
	}
	vCity4 := nestedField(vp, "Address", "City")
	fmt.Printf("Dynamic path helper (Address.City) = %v\n", vCity4.Interface()) // Paris

	// ------------------------------------------------------------------
	// 3. Reading struct tags
	// ------------------------------------------------------------------
	fmt.Println("\n--- Struct tags ---")
	f, _ := tp.FieldByName("Email")
	tag := f.Tag
	fmt.Printf("Email tag: %q\n", tag)              // 'json:"email", xml:"-"'
	fmt.Printf("  json key: %q\n", tag.Get("json")) // 'email'
	fmt.Printf("  xml key:  %q\n", tag.Get("xml"))  // '-'

	// Iterate all tags
	fmt.Println("All json tags:")
	for f := range tp.Fields() {
		jsonTag := f.Tag.Get("json")
		if jsonTag != "" {
			fmt.Printf("  %-10s -> %q\n", f.Name, jsonTag) // "id" "name" "email" "age" "address"
		}
	}

	// ------------------------------------------------------------------
	// 4. Anonymous / embedded fields
	// ------------------------------------------------------------------
	fmt.Println("\n--- Embedded fields ---")
	type Base struct {
		ID   int
		Tags []string
	}
	type Wrapper struct {
		Base  // anonymous/embedded
		Label string
	}

	w := Wrapper{ID: 7, Tags: []string{"a", "b"}, Label: "hello"}
	vw := reflect.ValueOf(w)
	tw := reflect.TypeFor[Wrapper]()

	fmt.Printf("NumField = %d\n", tw.NumField()) // 2
	for i := range tw.NumField() {
		f := tw.Field(i)
		fmt.Printf("  Field %d: %-10s Anonymous/Embedded=%v type=%v\n", i, f.Name, f.Anonymous, f.Type) // [[Base, true, main.Base], [Label, false, string]]
	}

	// Access via embedded field then its field
	vBase := vw.FieldByName("Base")
	vID2 := vBase.FieldByName("ID")
	fmt.Printf("Via Base.ID = %v\n", vID2.Interface())                                     // ID = 7
	fmt.Printf("Via Base.ID = %v\n", vw.FieldByName("Base").FieldByName("ID").Interface()) // ID = 7

	// Access promoted field directly
	vID := vw.FieldByName("ID")
	fmt.Printf("\nPromoted field ID = %v\n", vID.Interface()) // ID = 7

	// ------------------------------------------------------------------
	// 5. Unexported fields (in Person)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Unexported fields ---")
	fNote, _ := tp.FieldByName("note")
	fmt.Printf("Field 'note': Exported=%v\n", fNote.PkgPath == "") // Exported=false (PkgPath == "" means not exported)
	vNote := vp.FieldByName("note")
	fmt.Printf("  CanInterface=%v\n", vNote.CanInterface())                                    // false
	fmt.Printf("  typed accessor String() = %q (works without Interface())\n", vNote.String()) // "secret"

	// ------------------------------------------------------------------
	// 6. Method lookup on structs
	// ------------------------------------------------------------------
	fmt.Println("\n--- Method lookup ---")
	fmt.Printf("NumMethod = %d\n", tp.NumMethod()) // 2
	for i := range tp.NumMethod() {
		m := tp.Method(i)
		fmt.Printf("  Method %d: %s  type=%v\n", i, m.Name, m.Type) // [Greet SetAge]
	}

	mGreet, ok := tp.MethodByName("Greet")
	if ok {
		fmt.Printf("\nMethodByName(\"Greet\"): found=%v  name=%s\n", ok, mGreet.Name) // <-
	} else {
		fmt.Println("\nMethodByName(\"Greet\"): not found")
	}

	// ------------------------------------------------------------------
	// 7. Field offset (advanced, rarely needed)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Field offset ---")
	fID, _ := tp.FieldByName("ID")
	fmt.Printf("Field ID Offset = %d bytes\n", fID.Offset) // 0
}
