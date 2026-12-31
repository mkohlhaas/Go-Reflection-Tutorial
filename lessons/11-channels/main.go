// Lesson 11: Channels
//
// Goal: Create and use channels via reflection — MakeChan, Send, Recv, Select,
// TrySend, TryRecv, Len, Cap.
//
// Key insight: reflect.Value.Send and reflect.Value.Recv operate on channel
// Values. reflect.Select lets you wait on multiple channel operations (like a
// select statement), returning the chosen case index, received Value, and whether
// it received.
//
// Run: make run-11-channels

package main

import (
	"fmt"
	"reflect"
	"time"
)

func main() {
	// ------------------------------------------------------------------
	// 1. Create a channel
	// ------------------------------------------------------------------
	fmt.Println("--- Create a channel ---")
	chType := reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]())
	ch := reflect.MakeChan(chType, 2)         // buffered channel of int, cap=2
	fmt.Printf("ch.Type() = %v\n", ch.Type()) // chan int
	fmt.Printf("ch.Cap()  = %d\n", ch.Cap())  // 2
	fmt.Printf("ch.Len()  = %d\n", ch.Len())  // 0

	// ------------------------------------------------------------------
	// 2. Send and Receive
	// ------------------------------------------------------------------
	fmt.Println("\n--- Send / Recv ---")

	// Send
	ch.Send(reflect.ValueOf(10))
	ch.Send(reflect.ValueOf(20))
	fmt.Printf("After sends: Len=%d\n", ch.Len()) // 2

	// Receive (blocks if empty)
	v1, ok1 := ch.Recv()
	fmt.Printf("Recv: %v, ok=%v\n", v1.Interface(), ok1) // 10

	v2, ok2 := ch.Recv()
	fmt.Printf("Recv: %v, ok=%v\n", v2.Interface(), ok2) // 20

	// Recv on empty channel blocks — use TryRecv for non-blocking
	v3, ok3 := ch.TryRecv()
	if ok3 {
		fmt.Printf("TryRecv on empty: %v, ok=%v\n", v3.Interface(), ok3)
	} else {
		fmt.Printf("TryRecv on empty: no value, ok=%v\n", ok3) // <-
	}

	// ------------------------------------------------------------------
	// 3. TrySend / TryRecv (non-blocking)
	// ------------------------------------------------------------------
	fmt.Println("\n--- TrySend / TryRecv ---")
	// buffered send/receive int channel (capacity=1)
	ch2 := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]()), 1)

	ok := ch2.TrySend(reflect.ValueOf(99))
	fmt.Printf("TrySend: ok=%v\n", ok) // true

	ok = ch2.TrySend(reflect.ValueOf(100))     // full, non-blocking
	fmt.Printf("TrySend on full: ok=%v\n", ok) // false

	v, ok := ch2.TryRecv()
	fmt.Printf("TryRecv: %v, ok=%v\n", v.Interface(), ok) // 99

	// ------------------------------------------------------------------
	// 4. reflect.Select — wait on multiple channel ops (like `select`)
	// ------------------------------------------------------------------
	fmt.Println("\n--- reflect.Select ---")

	// buffered send/receive int channel (capacity=1)
	chA := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]()), 1)

	// Demo 1: with a SelectDefault case, default wins immediately when nothing is ready
	cases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: chA}, // 0
		{Dir: reflect.SelectDefault},         // 1
	}
	chosen, _, recvOk := reflect.Select(cases)
	fmt.Printf("with default: chosen=%d recvOk=%v\n", chosen, recvOk) // chosen=1 (default), recvOk=false

	// Demo 2: without default, Select blocks until a send arrives on chA
	go func() {
		time.Sleep(50 * time.Millisecond)
		chA.Send(reflect.ValueOf(1))
	}()
	chosen, recvValue, recvOk := reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: chA},
	})
	fmt.Printf("recv case: chosen=%d recvValue=%v recvOk=%v\n", chosen, recvValue.Interface(), recvOk) // chosen=0 recvValue=1 recvOk=true
	// Demo 3: a send case on a buffered channel with free capacity
	chB := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]()), 1) // send/receive channel
	chosen, _, _ = reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectSend, Chan: chB, Send: reflect.ValueOf(42)}, // send to chB
	})
	sent, _ := chB.Recv()                                                  // receive from chB
	fmt.Printf("send case: chosen=%d sent=%v\n", chosen, sent.Interface()) // chosen=0 sent=42

	// Demo 4: receiving from a closed channel returns the zero value and ok=false
	closed := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]()), 0)
	closed.Close()
	vClosed, okClosed := closed.Recv()
	fmt.Printf("closed channel: value=%v ok=%v IsValid=%v\n",
		vClosed.Interface(), okClosed, vClosed.IsValid()) // value=0 ok=false IsValid=true

	// ------------------------------------------------------------------
	// 5. Channel direction
	// ------------------------------------------------------------------
	fmt.Println("\n--- Channel direction ---")
	recvOnly := reflect.ChanOf(reflect.RecvDir, reflect.TypeFor[int]())
	sendOnly := reflect.ChanOf(reflect.SendDir, reflect.TypeFor[int]())
	both := reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]())
	fmt.Printf("recv-only:  %v\n", recvOnly) // recv-only:  <-chan int
	fmt.Printf("send-only:  %v\n", sendOnly) // send-only:  chan<- int
	fmt.Printf("both-dir:   %v\n", both)     // both-dir:   chan int

	// ------------------------------------------------------------------
	// 6. Len / Cap on channels
	// ------------------------------------------------------------------
	fmt.Println("\n--- Len / Cap ---")
	bufCh := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]()), 3)
	bufCh.Send(reflect.ValueOf(1))
	bufCh.Send(reflect.ValueOf(2))
	fmt.Printf("Cap=%d  Len=%d\n", bufCh.Cap(), bufCh.Len()) // Cap=3  Len=2
	bufCh.Recv()
	fmt.Printf("after one Recv: Cap=%d  Len=%d\n", bufCh.Cap(), bufCh.Len()) // after one Recv: Cap=3  Len=1
}
