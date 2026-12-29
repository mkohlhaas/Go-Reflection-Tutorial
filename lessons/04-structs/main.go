// Lesson 4: Structs Deep Dive
//
// Goal: Inspect struct fields, read struct tags, handle embedded/anonymous
// fields, and look up methods by name.
//
// Run: go run ./lessons/04-structs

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

	vp := reflect.ValueOf(p)
	tp := reflect.TypeOf(p)

	fmt.Printf("NumField = %d\n", tp.NumField())
	for i := 0; i < tp.NumField(); i++ {
		f := tp.Field(i)
		fv := vp.Field(i)
		fmt.Printf("  Field %d: %-10s type=%-15s tag=%q\n", i, f.Name, f.Type, f.Tag)
		_ = fv
	}

	// ------------------------------------------------------------------
	// 2. FieldByName and FieldByIndex
	// ------------------------------------------------------------------
	fmt.Println("\n--- FieldByName / FieldByIndex ---")
	vName := vp.FieldByName("Name")
	fmt.Printf("FieldByName(\"Name\") = %v\n", vName.Interface())

	// Nested field: Address.City -> index [4, 0]
	vCity := vp.FieldByIndex([]int{4, 0})
	fmt.Printf("FieldByIndex([4,0]) (Address.City) = %v\n", vCity.Interface())

	// ------------------------------------------------------------------
	// 3. Reading struct tags
	// ------------------------------------------------------------------
	fmt.Println("\n--- Struct tags ---")
	f, _ := tp.FieldByName("Email")
	tag := f.Tag
	fmt.Printf("Email tag: %q\n", tag)
	fmt.Printf("  json key: %q\n", tag.Get("json"))
	fmt.Printf("  xml key:  %q\n", tag.Get("xml"))

	// Iterate all tags
	fmt.Println("All json tags:")
	for i := 0; i < tp.NumField(); i++ {
		f := tp.Field(i)
		jsonTag := f.Tag.Get("json")
		if jsonTag != "" {
			fmt.Printf("  %-10s -> %q\n", f.Name, jsonTag)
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

	w := Wrapper{Base: Base{ID: 7, Tags: []string{"a", "b"}}, Label: "hello"}
	vw := reflect.ValueOf(w)
	tw := reflect.TypeOf(w)

	fmt.Printf("NumField = %d\n", tw.NumField())
	for i := 0; i < tw.NumField(); i++ {
		f := tw.Field(i)
		fmt.Printf("  Field %d: %-10s Anonymous=%v type=%v\n", i, f.Name, f.Anonymous, f.Type)
	}

	// Access promoted field directly
	vID := vw.FieldByName("ID")
	fmt.Printf("\nPromoted field ID = %v\n", vID.Interface())

	// Access via embedded field then its field
	vBase := vw.FieldByName("Base")
	vID2 := vBase.FieldByName("ID")
	fmt.Printf("Via Base.ID = %v\n", vID2.Interface())

	// ------------------------------------------------------------------
	// 5. Unexported fields
	// ------------------------------------------------------------------
	fmt.Println("\n--- Unexported fields ---")
	fNote, _ := tp.FieldByName("note")
	fmt.Printf("Field 'note': Exported=%v\n", fNote.PkgPath == "") // PkgPath == "" means exported
	vNote := vp.FieldByName("note")
	fmt.Printf("  CanInterface=%v\n", vNote.CanInterface())
	// vNote.Interface() would panic — unexported

	// ------------------------------------------------------------------
	// 6. Method lookup on structs
	// ------------------------------------------------------------------
	fmt.Println("\n--- Method lookup ---")
	fmt.Printf("NumMethod = %d\n", tp.NumMethod())
	for i := 0; i < tp.NumMethod(); i++ {
		m := tp.Method(i)
		fmt.Printf("  Method %d: %s  type=%v\n", i, m.Name, m.Type)
	}

	mGreet, ok := tp.MethodByName("Greet")
	fmt.Printf("\nMethodByName(\"Greet\"): found=%v  name=%s\n", ok, mGreet.Name)

	// ------------------------------------------------------------------
	// 7. Field offset (advanced, rarely needed)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Field offset ---")
	fID, _ := tp.FieldByName("ID")
	fmt.Printf("Field ID Offset = %d bytes\n", fID.Offset)

	fmt.Println("\nDone — see lessons/05-settability for modifying values")
}
