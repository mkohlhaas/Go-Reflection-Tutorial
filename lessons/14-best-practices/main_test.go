package main

import "testing"

func TestSafeField(t *testing.T) {
	u := User{ID: 1, Name: "Ada"}
	var nilUser *User

	cases := []struct {
		name    string
		obj     any
		field   string
		wantVal string
		wantOk  bool
	}{
		{"string field", &u, "Name", "Ada", true},
		{"non-string field", &u, "ID", "", false},
		{"missing field", &u, "Nope", "", false},
		{"non-pointer", u, "Name", "", false},
		{"nil pointer", nilUser, "Name", "", false},
		{"nil interface", nil, "Name", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := SafeField(tc.obj, tc.field)
			if got != tc.wantVal || ok != tc.wantOk {
				t.Fatalf("SafeField(%v, %q) = (%q, %v), want (%q, %v)",
					tc.obj, tc.field, got, ok, tc.wantVal, tc.wantOk)
			}
		})
	}
}

func TestIsUser(t *testing.T) {
	if !IsUser(User{}) {
		t.Fatal("IsUser(User{}) = false, want true")
	}
	if IsUser(42) {
		t.Fatal("IsUser(42) = true, want false")
	}
	if IsUser(&User{}) {
		t.Fatal("IsUser(&User{}) = true, want false")
	}
	if IsUser(nil) {
		t.Fatal("IsUser(nil) = true, want false")
	}
}

func TestTypeRegistry(t *testing.T) {
	reg := NewTypeRegistry()
	reg.Register(User{})
	reg.Register(Point{})
	reg.Register(nil) // ignored, no type

	if got := len(reg.Types()); got != 2 {
		t.Fatalf("len(reg.Types()) = %d, want 2", got)
	}
	if !reg.IsRegistered(User{}) {
		t.Fatal("User not registered")
	}
	if !reg.IsRegistered(Point{}) {
		t.Fatal("Point not registered")
	}
	if reg.IsRegistered(42) {
		t.Fatal("int registered, want false")
	}
	if reg.IsRegistered(nil) {
		t.Fatal("nil registered, want false")
	}
}

var benchNameSink string

func BenchmarkGetNameDirect(b *testing.B) {
	u := User{ID: 1, Name: "Ada"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchNameSink = GetNameDirect(u)
	}
}

func BenchmarkGetNameReflect(b *testing.B) {
	u := User{ID: 1, Name: "Ada"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchNameSink = GetNameReflect(&u)
	}
}
