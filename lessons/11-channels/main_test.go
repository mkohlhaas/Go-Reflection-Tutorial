package main

import (
	"reflect"
	"testing"
)

func intChanType() reflect.Type {
	return reflect.ChanOf(reflect.BothDir, reflect.TypeOf(int(0)))
}

func TestSelectDefaultReturnsInvalidValue(t *testing.T) {
	ch := reflect.MakeChan(intChanType(), 1)
	chosen, recvValue, recvOk := reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: ch},
		{Dir: reflect.SelectDefault},
	})
	if chosen != 1 {
		t.Fatalf("chosen = %d, want 1 (default)", chosen)
	}
	if recvValue.IsValid() {
		t.Fatalf("default recvValue is valid (%v), want invalid zero Value", recvValue)
	}
	if recvOk {
		t.Fatal("default recvOk = true, want false")
	}
}

func TestClosedChannelRecvReturnsValidZero(t *testing.T) {
	ch := reflect.MakeChan(intChanType(), 0)
	ch.Close()

	v, ok := ch.Recv()
	if !v.IsValid() {
		t.Fatal("closed channel Recv returned invalid Value, want valid zero int")
	}
	if v.Kind() != reflect.Int || v.Int() != 0 {
		t.Fatalf("closed channel Recv = %v (kind %v), want int 0", v, v.Kind())
	}
	if ok {
		t.Fatal("closed channel Recv ok = true, want false")
	}
}

func TestSelectRecvAndSend(t *testing.T) {
	recvCh := reflect.MakeChan(intChanType(), 1)
	recvCh.Send(reflect.ValueOf(5))

	chosen, v, ok := reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: recvCh},
	})
	if chosen != 0 || !ok || v.Int() != 5 {
		t.Fatalf("recv select = {chosen:%d value:%v ok:%v}, want {0 5 true}", chosen, v, ok)
	}

	sendCh := reflect.MakeChan(intChanType(), 1)
	chosen, _, _ = reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectSend, Chan: sendCh, Send: reflect.ValueOf(42)},
	})
	if chosen != 0 {
		t.Fatalf("send select chosen = %d, want 0", chosen)
	}
	sent, ok := sendCh.Recv()
	if !ok || sent.Int() != 42 {
		t.Fatalf("sent value = {value:%v ok:%v}, want {42 true}", sent, ok)
	}
}
