package main

import (
	"strings"
	"testing"
)

type testPerson struct {
	Name string
	Age  int
	note string
}

func TestSetFieldByNameSuccess(t *testing.T) {
	p := testPerson{Name: "Ada", Age: 30}
	if err := SetFieldByName(&p, "Name", "Grace"); err != nil {
		t.Fatalf("SetFieldByName(Name) error: %v", err)
	}
	if p.Name != "Grace" {
		t.Fatalf("p.Name = %q, want Grace", p.Name)
	}
	if err := SetFieldByName(&p, "Age", 31); err != nil {
		t.Fatalf("SetFieldByName(Age) error: %v", err)
	}
	if p.Age != 31 {
		t.Fatalf("p.Age = %d, want 31", p.Age)
	}
}

func TestSetFieldByNameErrors(t *testing.T) {
	p := testPerson{Name: "Ada", Age: 30}
	var nilPerson *testPerson
	n := 1

	cases := []struct {
		name    string
		obj     any
		field   string
		value   any
		wantErr string
	}{
		{"unexported field", &p, "note", "secret", "not settable"},
		{"missing field", &p, "Nope", 1, "not found"},
		{"nil value", &p, "Name", nil, "value must not be nil"},
		{"wrong type", &p, "Age", "31", "not assignable"},
		{"non-pointer", p, "Name", "Grace", "non-nil pointer"},
		{"nil pointer", nilPerson, "Name", "Grace", "non-nil pointer"},
		{"pointer to non-struct", &n, "X", 1, "point to a struct"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := SetFieldByName(tc.obj, tc.field, tc.value)
			if err == nil {
				t.Fatalf("SetFieldByName(%s) returned nil error, want error containing %q", tc.name, tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
