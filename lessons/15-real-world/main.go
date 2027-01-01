// Lesson 15: Real-World Examples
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
// Run: make run-15-real-world

package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	SKU   string  `json:"-"` // skipped
	note  string  // unexported, skipped regardless (no json tag)
}

// ------------------------------------------------------------------
// Example 1: Mini tag-based marshaler
// ------------------------------------------------------------------

// Marshal writes a flat struct to a string using the "json" tag as the key.
// Only exported fields with a json tag are included; tag "-" means skip.
// This is a minimal JSON-like teaching demo, not a drop-in replacement for
// encoding/json: omitempty is not implemented and nested values use %v.
func Marshal(v any) (string, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem() // dereference
	}
	if rv.Kind() != reflect.Struct {
		return "", fmt.Errorf("Marshal expects a struct or pointer to struct, got %T", v)
	}
	rt := rv.Type()

	var sb strings.Builder
	sb.WriteString("{")
	first := true
	for i := range rt.NumField() {
		field := rt.Field(i)
		if field.PkgPath != "" {
			continue // unexported
		}
		tag := field.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		// Handle "json:\"name,omitempty\"" -> name
		name, _, _ := strings.Cut(tag, ",")
		fv := rv.Field(i)
		if !fv.CanInterface() {
			continue
		}
		if !first {
			sb.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&sb, "%q: %s", name, formatValue(fv))
	}
	sb.WriteString("}")
	return sb.String(), nil
}

// formatValue renders a value for the mini serializer, quoting strings.
func formatValue(v reflect.Value) string {
	if v.Kind() == reflect.String {
		return fmt.Sprintf("%q", v.String())
	}
	return fmt.Sprintf("%v", v.Interface())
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

// Version is a pointer-receiver method: only visible when obj is passed as *Service.
func (s *Service) Version() string { return "v1" }

// CallMethodByName looks up a method on obj by name and calls it with args.
// It supports variadic methods (pass variadic values individually) and untyped
// nil arguments for nil-able parameters.
func CallMethodByName(obj any, methodName string, args ...any) ([]reflect.Value, error) {
	v := reflect.ValueOf(obj)
	if !v.IsValid() {
		return nil, fmt.Errorf("obj must not be nil")
	}
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return nil, fmt.Errorf("obj must not be a nil pointer")
	}
	// Don't dereference pointers: the pointer method set includes value methods too.
	m := v.MethodByName(methodName)
	if !m.IsValid() {
		return nil, fmt.Errorf("method %q not found on %T", methodName, obj)
	}
	mType := m.Type()
	variadic := mType.IsVariadic()
	numIn := mType.NumIn()
	if variadic {
		if len(args) < numIn-1 {
			return nil, fmt.Errorf("method %q expects at least %d args, got %d", methodName, numIn-1, len(args))
		}
	} else if len(args) != numIn {
		return nil, fmt.Errorf("method %q expects %d args, got %d", methodName, numIn, len(args))
	}
	rv := make([]reflect.Value, len(args))
	for i, a := range args {
		var paramType reflect.Type
		if variadic && i >= numIn-1 {
			paramType = mType.In(numIn - 1).Elem()
		} else {
			paramType = mType.In(i)
		}
		if a == nil {
			if !isNilable(paramType.Kind()) {
				return nil, fmt.Errorf("arg %d: nil is not assignable to %v", i, paramType)
			}
			rv[i] = reflect.Zero(paramType)
			continue
		}
		rv[i] = reflect.ValueOf(a)
		if !rv[i].Type().AssignableTo(paramType) {
			return nil, fmt.Errorf("arg %d type %v not assignable to %v", i, rv[i].Type(), paramType)
		}
	}
	return m.Call(rv), nil
}

func isNilable(k reflect.Kind) bool {
	switch k {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return true
	}
	return false
}

// ------------------------------------------------------------------
// Example 3: Generic sort by field name (ascending)
// ------------------------------------------------------------------

// makeLess returns a comparison function for field on a slice.
func makeLess(slice reflect.Value, field reflect.StructField) (func(i, j int) bool, error) {
	fieldAt := func(idx int) reflect.Value {
		elem := slice.Index(idx) // element of the slice: e.g. Order or *Order
		if elem.Kind() == reflect.Pointer {
			elem = elem.Elem() // *Order -> Order
		}
		return elem.FieldByIndex(field.Index)
	}

	switch field.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return func(i, j int) bool { return fieldAt(i).Int() < fieldAt(j).Int() }, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return func(i, j int) bool { return fieldAt(i).Uint() < fieldAt(j).Uint() }, nil
	case reflect.Float32, reflect.Float64:
		return func(i, j int) bool { return fieldAt(i).Float() < fieldAt(j).Float() }, nil
	case reflect.String:
		return func(i, j int) bool { return fieldAt(i).String() < fieldAt(j).String() }, nil
	default:
		return nil, fmt.Errorf("SortByField does not support field %q of kind %v", field.Name, field.Type.Kind())
	}
}

// SortByField sorts a slice of structs (or pointers to structs) by the named
// field (ascending). It supports signed/unsigned integer, float, and string
// fields, and returns an error for unsupported kinds or nil pointer elements.
func SortByField(slice any, fieldName string) error {
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("SortByField needs a pointer to a slice")
	}
	v = v.Elem()
	if v.Kind() != reflect.Slice {
		return fmt.Errorf("SortByField needs a slice, got %T", slice)
	}
	if v.Len() == 0 {
		return nil
	}

	elemType := v.Type().Elem()
	isPtr := elemType.Kind() == reflect.Pointer
	if isPtr {
		elemType = elemType.Elem()
	}
	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("SortByField needs a slice of structs (or pointers to structs), got %s", v.Type().Elem())
	}

	field, ok := elemType.FieldByName(fieldName)
	if !ok {
		return fmt.Errorf("field %q not found on %s", fieldName, elemType)
	}
	if !field.IsExported() {
		return fmt.Errorf("field %q on %s is unexported", fieldName, elemType)
	}

	// Generate the sorting function
	less, err := makeLess(v, field) // v is the slice of structs or pointers to structs
	if err != nil {
		return err
	}

	if isPtr {
		for i := range v.Len() {
			if v.Index(i).IsNil() {
				return fmt.Errorf("SortByField: nil pointer element at index %d", i)
			}
		}
	}

	// Sort
	sort.Slice(v.Interface(), less)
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

// StructToMap converts a struct's exported fields to a map[string]any using
// field names as keys. Nested structs are converted recursively; pointers and
// slices are stored as-is, and structs with only unexported fields (e.g.
// time.Time) become empty maps.
func StructToMap(v any) (map[string]any, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %T", v)
	}
	rt := rv.Type()
	out := make(map[string]any, rt.NumField())
	for i := range rt.NumField() {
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
	fmt.Printf("Marshal(Product) = %s (err=%v)\n", s, err) // {"id": 101, "name": "Widget", "price": 9.99} (err=<nil>)

	fmt.Println("\n=== Example 2: Dynamic method call ===")
	svc := Service{}
	res, err := CallMethodByName(svc, "GetUser", 42)
	showCall("Call GetUser(42)", res, err) // user-42

	res, err = CallMethodByName(svc, "HealthCheck")
	showCall("Call HealthCheck()", res, err) // ok

	res, err = CallMethodByName(svc, "Update", "Ada", 30)
	showCall("Call Update(\"Ada\", 30)", res, err) // updated Ada (30)

	res, err = CallMethodByName(&svc, "Version")
	showCall("Call Version() on *Service", res, err) // v1

	_, err = CallMethodByName(svc, "Update", nil, 30)
	fmt.Printf("Call Update(nil, 30): err=%v\n", err) // err=arg 0: nil is not assignable to string

	_, err = CallMethodByName(svc, "NotAMethod")
	fmt.Printf("Call NotAMethod: err=%v\n", err) // err=method "NotAMethod" not found on main.Service

	fmt.Println("\n=== Example 3: Sort by field ===")
	orders := []Order{
		{ID: 3, Total: 55.0, Status: "shipped"},
		{ID: 1, Total: 10.0, Status: "pending"},
		{ID: 2, Total: 33.0, Status: "shipped"},
	}
	fmt.Println("Before:", orders) // [{3 55 shipped} {1 10 pending} {2 33 shipped}]
	err = SortByField(&orders, "Total")
	fmt.Printf("After sort by Total (err=%v): %+v\n", err, orders) // [{ID:1 Total:10 Status:pending} {ID:2 Total:33 Status:shipped} {ID:3 Total:55 Status:shipped}]

	err = SortByField(&orders, "ID")
	fmt.Printf("After sort by ID (err=%v): %+v\n", err, orders) // [{ID:1 Total:10 Status:pending} {ID:2 Total:33 Status:shipped} {ID:3 Total:55 Status:shipped}]

	fmt.Println("\n=== Example 4: Struct to map ===")
	person := Person{
		Name: "Ada",
		Age:  30,
		Home: Address{City: "Paris", ZipCode: "75001"},
		note: "secret",
	}
	m, err := StructToMap(person)
	fmt.Printf("StructToMap (err=%v): %+v\n", err, m) // map[Age:30 Home:map[City:Paris ZipCode:75001] Name:Ada]
}

func showCall(label string, res []reflect.Value, err error) {
	if err != nil {
		fmt.Printf("%s: err=%v\n", label, err)
		return
	}
	if len(res) == 0 {
		fmt.Printf("%s = (no results)\n", label)
		return
	}
	fmt.Printf("%s = %v\n", label, res[0].Interface())
}
