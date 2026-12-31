# Go Variadic Parameters & Reflection

## Can I Mix Normal Function Parameters with Variadic Parameters in Go?

**Yes.** You can mix normal parameters with variadic parameters in Go, provided the variadic parameter is the **last** parameter in the function signature.

### Rules

- A Go function can have only **one** variadic parameter.
- The variadic parameter must appear at the **end** of the parameter list.
- Inside the function, the variadic parameter is a standard slice (`[]T`).
- Normal parameters are required; variadic arguments are optional (zero or more).

### Syntax Example

```go
package main

import "fmt"

func sumWithPrefix(prefix string, numbers ...int) {
	total := 0
	for _, num := range numbers {
		total += num
	}
	fmt.Printf("%s: %d\n", prefix, total)
}

func main() {
	// Normal param + multiple variadic args
	sumWithPrefix("Total", 1, 2, 3, 4) // Output: Total: 10

	// Normal param + zero variadic args
	sumWithPrefix("Empty") // Output: Empty: 0

	// Passing an existing slice using '...'
	nums := []int{5, 10, 15}
	sumWithPrefix("Slice total", nums...) // Output: Slice total: 30
}
```

### Invalid Example (Compile Error)

```go
func invalid(a ...int, b string) // ❌ variadic not last
```

---

## How Variadic Parameters Work in Reflection

In Go's `reflect` package, a variadic parameter is represented as a **standard slice** (`[]T`) at the end of the parameter list, paired with a boolean flag (`IsVariadic() == true`) on the function's `reflect.Type`.

### 1. Inspecting the Function Signature

```go
package main

import (
	"fmt"
	"reflect"
)

func sumWithPrefix(prefix string, numbers ...int) {}

func main() {
	t := reflect.TypeOf(sumWithPrefix)

	fmt.Println("Is variadic:", t.IsVariadic()) // true
	fmt.Println("NumIn:", t.NumIn())            // 2

	for i := 0; i < t.NumIn(); i++ {
		// Index 0: string
		// Index 1: []int (treated as a slice in reflection)
		fmt.Printf("Param %d: %v\n", i, t.In(i))
	}
}
```

**Key insight:** Even though the parameter is declared as `...int`, `t.In(1)` reports `[]int`.

---

### 2. Calling the Function: `Call` vs `CallSlice`

Because reflection treats the variadic parameter as a slice, Go provides two invocation methods on `reflect.Value`:

| Method | Use When | How to Pass Variadic Args |
|--------|----------|---------------------------|
| `fn.Call(in)` | Calling like normal Go code | Each element as separate `reflect.Value` in the `in` slice |
| `fn.CallSlice(in)` | You already have a slice | Pre-packaged as a single slice `reflect.Value` (like `slice...`) |

```go
fn := reflect.ValueOf(sumWithPrefix)

// Approach 1: Call() — pass individual elements
args1 := []reflect.Value{
	reflect.ValueOf("Total"),
	reflect.ValueOf(1),
	reflect.ValueOf(2),
	reflect.ValueOf(3),
}
fn.Call(args1) // Output: Total: 6

// Approach 2: CallSlice() — pass a single slice for the last argument
nums := []int{5, 10, 15}
args2 := []reflect.Value{
	reflect.ValueOf("Slice total"),
	reflect.ValueOf(nums),
}
fn.CallSlice(args2) // Output: Slice total: 30
```

---

### 3. Creating a Variadic Function with `reflect.MakeFunc`

When dynamically generating a function at runtime, define the type using `reflect.FuncOf` with `variadic = true`. The implementation callback receives normal arguments followed by a single `reflect.Value` representing the variadic slice.

```go
// Define type: func(string, ...int)
fnType := reflect.FuncOf(
	[]reflect.Type{reflect.TypeOf(""), reflect.TypeOf([]int{})},
	nil,  // no return values
	true, // isVariadic = true
)

dynamicFn := reflect.MakeFunc(fnType, func(args []reflect.Value) []reflect.Value {
	prefix := args[0].String()
	// args[1] is automatically bundled as a []int reflect.Value
	nums := args[1].Interface().([]int)

	total := 0
	for _, n := range nums {
		total += n
	}
	fmt.Printf("%s: %d\n", prefix, total)
	return nil
})

// Cast back to a normal Go function and call it
typedFn := dynamicFn.Interface().(func(string, ...int))
typedFn("Dynamic", 10, 20) // Output: Dynamic: 30
```

---

### Key Pitfalls

- **`CallSlice` panic:** Calling `CallSlice` on a non-variadic function, or passing individual elements instead of a slice as the final `reflect.Value`, causes a runtime panic.
- **`FuncOf` panic:** Setting `variadic = true` in `reflect.FuncOf` requires the final input type to be a slice type (e.g., `[]int`), otherwise it panics.

---

## `reflect.ValueOf` — The Universal Translator

**Mental model:** Whenever you cross from normal Go into the `reflect` world, `reflect.ValueOf(x)` boxes your value with its type metadata.

```go
// Normal Go → Reflection
v := reflect.ValueOf(42)        // int
v := reflect.ValueOf("hello")   // string
v := reflect.ValueOf([]int{1,2}) // []int
```

### Three Gotchas

#### 1. Passing `nil`

`reflect.ValueOf(nil)` returns an **invalid zero Value** (panics on `Call()`).

```go
// ❌ Panics on Call()
reflect.ValueOf(nil)

// ✅ Give nil a type first
nilArg := reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())
```

#### 2. Interfaces Get Unpacked

`reflect.ValueOf(interfaceVar)` boxes the **concrete underlying type**, not the interface.

```go
var r io.Reader = os.Stdin
v := reflect.ValueOf(r) // Type is *os.File, not io.Reader

// To preserve interface type:
v := reflect.ValueOf(&r).Elem() // Type is io.Reader
```

#### 3. Modifying Variables Requires Pointers

`reflect.ValueOf(x)` copies `x`. To modify, pass a pointer and dereference.

```go
x := 10
v := reflect.ValueOf(&x).Elem() // Box pointer, then dereference
v.SetInt(20)                    // x is now 20
```

---

## Summary

| Task | Reflection Approach |
|------|---------------------|
| Inspect variadic function | `t.IsVariadic()`, `t.In(i)` returns slice type |
| Call with discrete args | `fn.Call([]reflect.Value{...})` |
| Call with existing slice | `fn.CallSlice([]reflect.Value{..., reflect.ValueOf(slice)})` |
| Create variadic function | `reflect.FuncOf(inTypes, outTypes, true)` + `reflect.MakeFunc` |
| Box normal values | `reflect.ValueOf(x)` (with gotchas above) |

This covers the essentials of mixing normal and variadic parameters in Go and working with them through reflection.