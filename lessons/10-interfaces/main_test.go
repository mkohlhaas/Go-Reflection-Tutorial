package main

import (
	"io"
	"reflect"
	"testing"
)

func TestValueOfUnwrapsInterface(t *testing.T) {
	var r Reader = &StringReader{data: "hi"}
	v := reflect.ValueOf(r)

	if v.Kind() != reflect.Pointer {
		t.Fatalf("ValueOf(interface).Kind() = %v, want Pointer", v.Kind())
	}
	if v.Type() != reflect.TypeOf((*StringReader)(nil)) {
		t.Fatalf("ValueOf(interface).Type() = %v, want *main.StringReader", v.Type())
	}
	if v.Elem().Kind() != reflect.Struct {
		t.Fatalf("ValueOf(interface).Elem().Kind() = %v, want Struct", v.Elem().Kind())
	}

	box := reflect.ValueOf(&r).Elem()
	if box.Kind() != reflect.Interface {
		t.Fatalf("ValueOf(&r).Elem().Kind() = %v, want Interface", box.Kind())
	}
}

func TestTypedNilInterface(t *testing.T) {
	var p *StringReader
	var r Reader = p

	if r == nil {
		t.Fatal("typed nil interface == nil, want false")
	}
	if got := reflect.TypeOf(r); got != reflect.TypeOf((*StringReader)(nil)) {
		t.Fatalf("TypeOf(typed nil) = %v, want *main.StringReader", got)
	}

	v := reflect.ValueOf(r)
	if !v.IsValid() || v.Kind() != reflect.Pointer || !v.IsNil() {
		t.Fatalf("ValueOf(typed nil) = {valid:%v kind:%v nil:%v}, want {true Pointer true}",
			v.IsValid(), v.Kind(), v.IsNil())
	}

	box := reflect.ValueOf(&r).Elem() // the interface slot itself
	if box.Kind() != reflect.Interface || box.IsNil() {
		t.Fatalf("interface slot = {kind:%v nil:%v}, want {Interface false}", box.Kind(), box.IsNil())
	}
	if !box.Elem().IsNil() {
		t.Fatal("Elem() of typed nil interface slot is not nil, want true")
	}
}

func TestUntypedNilInterface(t *testing.T) {
	var a any
	if a != nil {
		t.Fatal("zero any != nil")
	}
	if reflect.TypeOf(a) != nil {
		t.Fatal("TypeOf(nil interface) != nil")
	}
	if reflect.ValueOf(a).IsValid() {
		t.Fatal("ValueOf(nil interface).IsValid() = true, want false")
	}

	box := reflect.ValueOf(&a).Elem()
	if box.Kind() != reflect.Interface || !box.IsNil() {
		t.Fatalf("nil interface slot = {kind:%v nil:%v}, want {Interface true}", box.Kind(), box.IsNil())
	}
	if box.Elem().IsValid() {
		t.Fatal("Elem() of nil interface slot is valid, want false")
	}
}

func TestImplementsPointerReceiver(t *testing.T) {
	readerType := reflect.TypeOf((*Reader)(nil)).Elem()
	if reflect.TypeOf(StringReader{}).Implements(readerType) {
		t.Fatal("StringReader implements Reader, want false")
	}
	if !reflect.TypeOf(&StringReader{}).Implements(readerType) {
		t.Fatal("*StringReader does not implement Reader, want true")
	}
}

func TestStringReaderRead(t *testing.T) {
	r := &StringReader{data: "hello"}
	buf := make([]byte, 5)
	n, err := r.Read(buf)
	if n != 5 || err != nil || string(buf) != "hello" {
		t.Fatalf("first Read = (%d, %v) buf %q, want (5, nil) \"hello\"", n, err, buf)
	}
	n, err = r.Read(buf)
	if n != 0 || err != io.EOF {
		t.Fatalf("second Read = (%d, %v), want (0, io.EOF)", n, err)
	}
}
