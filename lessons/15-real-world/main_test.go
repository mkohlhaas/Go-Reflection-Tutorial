package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestMarshal(t *testing.T) {
	want := `{"id": 101, "name": "Widget", "price": 9.99}`
	p := Product{ID: 101, Name: "Widget", Price: 9.99, SKU: "SKU-1", note: "secret"}

	got, err := Marshal(p)
	if err != nil {
		t.Fatalf("Marshal(Product) error: %v", err)
	}
	if got != want {
		t.Fatalf("Marshal(Product) = %s, want %s", got, want)
	}

	got, err = Marshal(&p)
	if err != nil || got != want {
		t.Fatalf("Marshal(*Product) = (%s, %v), want (%s, nil)", got, err, want)
	}

	type tagged struct {
		A string `json:"a,omitempty"`
		B string `json:"b"`
		C string `json:"-"`
		D string
		e string
	}
	got, err = Marshal(tagged{A: "", B: "x", C: "skip", D: "no-tag", e: "secret"})
	if err != nil {
		t.Fatalf("Marshal(tagged) error: %v", err)
	}
	if want := `{"a": "", "b": "x"}`; got != want {
		t.Fatalf("Marshal(tagged) = %s, want %s (omitempty and no-tag fields are not omitted)", got, want)
	}

	if _, err := Marshal(nil); err == nil {
		t.Fatal("Marshal(nil) error = nil, want error")
	}
	if _, err := Marshal(42); err == nil {
		t.Fatal("Marshal(42) error = nil, want error")
	}
}

type variadicService struct{}

func (variadicService) Total(base int, nums ...int) int {
	total := base
	for _, n := range nums {
		total += n
	}
	return total
}

func (variadicService) Echo(p *int) *int { return p }

func TestCallMethodByName(t *testing.T) {
	svc := Service{}

	res, err := CallMethodByName(svc, "GetUser", 7)
	if err != nil || len(res) != 1 || res[0].Interface() != "user-7" {
		t.Fatalf("GetUser(7) = (%v, %v), want user-7", res, err)
	}

	res, err = CallMethodByName(&svc, "Version")
	if err != nil || len(res) != 1 || res[0].Interface() != "v1" {
		t.Fatalf("Version() = (%v, %v), want v1", res, err)
	}

	res, err = CallMethodByName(&svc, "GetUser", 8) // pointer includes value methods
	if err != nil || len(res) != 1 || res[0].Interface() != "user-8" {
		t.Fatalf("(*Service).GetUser(8) = (%v, %v), want user-8", res, err)
	}

	if _, err = CallMethodByName(svc, "Version"); err == nil {
		t.Fatal("Version on value returned nil error, want not found")
	}
	if _, err = CallMethodByName(svc, "Update", nil, 30); err == nil {
		t.Fatal("Update(nil, 30) returned nil error, want error")
	}
	if _, err = CallMethodByName(svc, "Update", "Ada"); err == nil {
		t.Fatal("Update(\"Ada\") returned nil error, want arg count error")
	}
	if _, err = CallMethodByName(svc, "Update", 1, 30); err == nil {
		t.Fatal("Update(1, 30) returned nil error, want type error")
	}
	if _, err = CallMethodByName(nil, "X"); err == nil {
		t.Fatal("CallMethodByName(nil) returned nil error, want error")
	}
	var nilSvc *Service
	if _, err = CallMethodByName(nilSvc, "Version"); err == nil {
		t.Fatal("CallMethodByName(nil pointer) returned nil error, want error")
	}
}

func TestCallMethodByNameVariadicAndNilArg(t *testing.T) {
	vs := variadicService{}
	res, err := CallMethodByName(vs, "Total", 10, 1, 2)
	if err != nil || len(res) != 1 || res[0].Int() != 13 {
		t.Fatalf("Total(10, 1, 2) = (%v, %v), want 13", res, err)
	}
	res, err = CallMethodByName(vs, "Total", 10)
	if err != nil || res[0].Int() != 10 {
		t.Fatalf("Total(10) = (%v, %v), want 10", res, err)
	}
	if _, err = CallMethodByName(vs, "Total"); err == nil {
		t.Fatal("Total() returned nil error, want minimum arg count error")
	}
	if _, err = CallMethodByName(vs, "Total", "bad"); err == nil {
		t.Fatal("Total(\"bad\") returned nil error, want type error")
	}

	res, err = CallMethodByName(vs, "Echo", nil) // nil is valid for *int
	if err != nil || len(res) != 1 || !res[0].IsNil() {
		t.Fatalf("Echo(nil) = (%v, %v), want nil *int", res, err)
	}
}

func TestSortByField(t *testing.T) {
	orders := []Order{
		{ID: 3, Total: 55},
		{ID: 1, Total: 10},
		{ID: 2, Total: 33},
	}
	if err := SortByField(&orders, "Total"); err != nil {
		t.Fatalf("SortByField(Total) error: %v", err)
	}
	if got := []int{orders[0].ID, orders[1].ID, orders[2].ID}; !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("order IDs after Total sort = %v, want [1 2 3]", got)
	}

	byStatus := []Order{
		{ID: 1, Status: "shipped"},
		{ID: 2, Status: "pending"},
	}
	if err := SortByField(&byStatus, "Status"); err != nil {
		t.Fatalf("SortByField(Status) error: %v", err)
	}
	if byStatus[0].ID != 2 {
		t.Fatalf("first order after Status sort = ID %d, want 2 (pending)", byStatus[0].ID)
	}

	ptrs := []*Order{{ID: 2}, {ID: 1}}
	if err := SortByField(&ptrs, "ID"); err != nil {
		t.Fatalf("SortByField(pointer elements) error: %v", err)
	}
	if ptrs[0].ID != 1 || ptrs[1].ID != 2 {
		t.Fatalf("pointer order IDs = [%d %d], want [1 2]", ptrs[0].ID, ptrs[1].ID)
	}

	type boolItem struct{ Active bool }
	items := []boolItem{{true}, {false}}
	if err := SortByField(&items, "Active"); err == nil || !strings.Contains(err.Error(), "does not support") {
		t.Fatalf("SortByField(bool) error = %v, want unsupported kind error", err)
	}
	if err := SortByField(&orders, "Nope"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("SortByField(missing field) error = %v, want not found error", err)
	}
	if err := SortByField(orders, "ID"); err == nil {
		t.Fatal("SortByField(non-pointer) error = nil, want error")
	}
	nilElems := []*Order{nil}
	if err := SortByField(&nilElems, "ID"); err == nil || !strings.Contains(err.Error(), "nil pointer") {
		t.Fatalf("SortByField(nil element) error = %v, want nil pointer error", err)
	}
}

type hiddenOnly struct {
	secret int
}

func TestStructToMap(t *testing.T) {
	p := Person{
		Name: "Ada",
		Age:  30,
		Home: Address{City: "Paris", ZipCode: "75001"},
		note: "secret",
	}
	m, err := StructToMap(p)
	if err != nil {
		t.Fatalf("StructToMap(Person) error: %v", err)
	}
	if m["Name"] != "Ada" || m["Age"] != 30 {
		t.Fatalf("StructToMap(Person) = %v, want Name=Ada Age=30", m)
	}
	if _, ok := m["note"]; ok {
		t.Fatal("StructToMap included unexported field note")
	}
	home, ok := m["Home"].(map[string]any)
	if !ok || home["City"] != "Paris" || home["ZipCode"] != "75001" {
		t.Fatalf("StructToMap Home = %#v, want nested map with City=Paris ZipCode=75001", m["Home"])
	}

	pm, err := StructToMap(&p)
	if err != nil || !reflect.DeepEqual(pm, m) {
		t.Fatalf("StructToMap(*Person) = (%v, %v), want same as value", pm, err)
	}

	hm, err := StructToMap(hiddenOnly{secret: 1})
	if err != nil || len(hm) != 0 {
		t.Fatalf("StructToMap(hiddenOnly) = (%v, %v), want empty map", hm, err)
	}

	if _, err = StructToMap(42); err == nil {
		t.Fatal("StructToMap(42) error = nil, want error")
	}
	var nilPerson *Person
	if _, err = StructToMap(nilPerson); err == nil {
		t.Fatal("StructToMap(nil *Person) error = nil, want error")
	}
}
