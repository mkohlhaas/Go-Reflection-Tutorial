// Lesson 14: Real-World Examples
//
// Goal: Apply reflection to realistic problems:
//
//   1. Tag-based marshaling (mini JSON-like serializer using struct tags)
//   2. Dynamic method invocation by name
//   3. Generic sort by field name
//   4. Struct-to-map conversion
//
// These combine everything from earlier lessons.
//
// Run: go run ./lessons/14-real-world

package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// ------------------------------------------------------------------
// Example 1: Mini tag-based marshaler
// ------------------------------------------------------------------

// Marshal writes a struct to a string using the "json" tag as the key.
// Only exported fields are included. Tag "-" means skip.
func Marshal(v interface{}) (string, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return "", fmt.Errorf("Marshal expects a struct or pointer to struct, got %T", v)
	}
	rt := rv.Type()

	var sb strings.Builder
	sb.WriteString("{")
	first := true
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if field.PkgPath != "" {
			continue // unexported
		}
		tag := field.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		// Handle "json:\"name,omitempty\"" -> name
		name := strings.Split(tag, ",")[0]
		fv := rv.Field(i)
		if !fv.CanInterface() {
			continue
		}
		if !first {
			sb.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&sb, "%q: %v", name, fv.Interface())
	}
	sb.WriteString("}")
	return sb.String(), nil
}

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	SKU   string  `json:"-"` // skipped
	note  string  // unexported, skipped regardless (no json tag)
}

// ------------------------------------------------------------------
// Example 2: Dynamic method invocation by name
// ------------------------------------------------------------------

type Service struct{}

func (s Service) GetUser(id int) string { return fmt.Sprintf("user-%d", id) }
func (s Service) HealthCheck() string   { return "ok" }
func (s Service) Update(name string, age int) string {
	return fmt.Sprintf("updated %s (%d)", name, age)
}

// CallMethodByName looks up a method on obj by name and calls it with args.
func CallMethodByName(obj interface{}, methodName string, args ...interface{}) ([]reflect.Value, error) {
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	m := v.MethodByName(methodName)
	if !m.IsValid() {
		return nil, fmt.Errorf("method %q not found on %T", methodName, obj)
	}
	mType := m.Type()
	if mType.NumIn() != len(args) {
		return nil, fmt.Errorf("method %q expects %d args, got %d", methodName, mType.NumIn(), len(args))
	}
	rv := make([]reflect.Value, len(args))
	for i, a := range args {
		rv[i] = reflect.ValueOf(a)
		if !rv[i].Type().AssignableTo(mType.In(i)) {
			return nil, fmt.Errorf("arg %d type %v not assignable to %v", i, rv[i].Type(), mType.In(i))
		}
	}
	return m.Call(rv), nil
}

// ------------------------------------------------------------------
// Example 3: Generic sort by field name (ascending)
// ------------------------------------------------------------------

// SortByField sorts a slice of structs by the named field (ascending).
// It uses reflection to read the field value of each element.
func SortByField(slice interface{}, fieldName string) error {
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("SortByField needs a pointer to a slice")
	}
	v = v.Elem()
	if v.Kind() != reflect.Slice {
		return fmt.Errorf("SortByField needs a slice, got %T", slice)
	}
	if v.Len() == 0 {
		return nil
	}

	// Validate the field exists on the element type
	elemType := v.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}
	_, ok := elemType.FieldByName(fieldName)
	if !ok {
		return fmt.Errorf("field %q not found on %s", fieldName, elemType)
	}

	less := func(i, j int) bool {
		vi := v.Index(i)
		vj := v.Index(j)
		if vi.Kind() == reflect.Ptr {
			vi = vi.Elem()
		}
		if vj.Kind() == reflect.Ptr {
			vj = vj.Elem()
		}
		fi := vi.FieldByName(fieldName)
		fj := vj.FieldByName(fieldName)
		switch fi.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return fi.Int() < fj.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return fi.Uint() < fj.Uint()
		case reflect.Float32, reflect.Float64:
			return fi.Float() < fj.Float()
		case reflect.String:
			return fi.String() < fj.String()
		default:
			return false // can't compare
		}
	}

	sort.Slice(v.Interface(), less) // sort.Slice itself uses reflection internally
	return nil
}

type Order struct {
	ID     int
	Total  float64
	Status string
}

// ------------------------------------------------------------------
// Example 4: Struct to map
// ------------------------------------------------------------------

// StructToMap converts an exported-struct to a map[string]interface{} using
// field names as keys. Nested structs are converted recursively.
func StructToMap(v interface{}) (map[string]interface{}, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %T", v)
	}
	rt := rv.Type()
	out := make(map[string]interface{}, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if field.PkgPath != "" {
			continue // unexported
		}
		fv := rv.Field(i)
		if field.Type.Kind() == reflect.Struct {
			nested, err := StructToMap(fv.Interface())
			if err != nil {
				return nil, err
			}
			out[field.Name] = nested
		} else {
			out[field.Name] = fv.Interface()
		}
	}
	return out, nil
}

type Address struct {
	City    string
	ZipCode string
}

type Person struct {
	Name string
	Age  int
	Home Address
	note string // unexported, skipped
}

// ------------------------------------------------------------------
// Main demo
// ------------------------------------------------------------------

func main() {
	fmt.Println("=== Example 1: Tag-based marshal ===")
	p := Product{ID: 101, Name: "Widget", Price: 9.99, SKU: "SKU-1", note: "secret"}
	s, err := Marshal(p)
	fmt.Printf("Marshal(Product) = %s (err=%v)\n", s, err)

	fmt.Println("\n=== Example 2: Dynamic method call ===")
	svc := Service{}
	res, err := CallMethodByName(svc, "GetUser", 42)
	fmt.Printf("Call GetUser(42) = %v (err=%v)\n", res[0].String(), err)

	res, err = CallMethodByName(svc, "HealthCheck")
	fmt.Printf("Call HealthCheck() = %v (err=%v)\n", res[0].String(), err)

	res, err = CallMethodByName(svc, "Update", "Ada", 30)
	fmt.Printf("Call Update(\"Ada\", 30) = %v (err=%v)\n", res[0].String(), err)

	_, err = CallMethodByName(svc, "NotAMethod")
	fmt.Printf("Call NotAMethod: err=%v\n", err)

	fmt.Println("\n=== Example 3: Sort by field ===")
	orders := []Order{
		{ID: 3, Total: 55.0, Status: "shipped"},
		{ID: 1, Total: 10.0, Status: "pending"},
		{ID: 2, Total: 33.0, Status: "shipped"},
	}
	fmt.Println("Before:", orders)
	err = SortByField(&orders, "Total")
	fmt.Printf("After sort by Total (err=%v): %+v\n", err, orders)

	err = SortByField(&orders, "ID")
	fmt.Printf("After sort by ID (err=%v): %+v\n", err, orders)

	fmt.Println("\n=== Example 4: Struct to map ===")
	person := Person{
		Name: "Ada",
		Age:  30,
		Home: Address{City: "Paris", ZipCode: "75001"},
		note: "secret",
	}
	m, err := StructToMap(person)
	fmt.Printf("StructToMap (err=%v): %+v\n", err, m)

	fmt.Println("\nAll real-world examples complete.")
}
