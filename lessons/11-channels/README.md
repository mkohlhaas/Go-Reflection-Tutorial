# Lesson 11: Channels

**Run:** `make run-11-channels`

## What you'll learn

- `reflect.ChanOf(dir, t)` — create a channel type (`RecvDir`, `SendDir`, `BothDir`)
- `reflect.MakeChan(t, cap)` — create a channel value
- `Send(value)`, `Recv()`, `TrySend()`, `TryRecv()` — send and receive
- `reflect.Select(cases)` — wait on multiple channel operations (like a `select` statement)
- `SelectCase{Dir, Chan, Send}` — build select cases
- `Len()`, `Cap()` — channel buffer length and capacity
- Closed channels: `Recv` returns the zero value with `ok == false` (the `Value` is valid); a select default case yields an invalid `recvValue` with `recvOk == false`

## Key takeaway

`reflect.Select` is the reflection equivalent of Go's `select` statement. It returns the chosen case index, the received value, and whether a value was received — essential for building reflective multiplexers.

## When to use this

Channel reflection is for dynamic concurrency wiring:

- Multiplexers selecting over channels configured or discovered at runtime
- Pub/sub and plugin buses creating channels with `ChanOf` / `MakeChan`
- Non-blocking coordination helpers using `TrySend` / `TryRecv`

```go
ch := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[string]()), 1)
ch.Send(reflect.ValueOf("hello"))

cases := []reflect.SelectCase{
    {Dir: reflect.SelectRecv, Chan: ch},
    {Dir: reflect.SelectDefault},
}
chosen, got, ok := reflect.Select(cases) // 0, "hello", true
```

The standard, idiomatic Go equivalent:

```go
package main

import "fmt"

func main() {
	ch := make(chan string, 1)
	ch <- "hello"

	select {
	case got, ok := <-ch:
		fmt.Println(0, got, ok) // 0 hello true
	default:
		fmt.Println(1, "", false)
	}
}
```

## Gotchas

- `Recv()` blocks if the channel is empty — use `TryRecv()` for non-blocking receives
- `Send()` blocks if a buffered channel is full — use `TrySend()` for non-blocking sends
- `reflect.Select` with a `SelectDefault` case behaves like Go's `default` — it's chosen immediately if no other case is ready
- When `reflect.Select` chooses the default case, the received `Value` is invalid — check `recvOk` or `IsValid()` before calling `.Interface()`
- Receiving from a closed channel returns the element type's zero value (a valid `Value`) and `ok == false`
- Channel direction matters: you can't `Send` on a `RecvDir` channel or `Recv` on a `SendDir` channel

## Example

```go
ch := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[int]()), 2)
ch.Send(reflect.ValueOf(10))
v, ok := ch.Recv() // v = 10, ok = true
```
