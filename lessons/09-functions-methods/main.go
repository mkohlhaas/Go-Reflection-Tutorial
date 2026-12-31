// Lesson 9: Functions and Methods
//
// Goal: Call functions and methods dynamically via reflection.
//
// Key operations:
//   - reflect.ValueOf(fn).Call([]reflect.Value) — invoke a function
//   - CallSlice — for variadic functions
//   - NumIn/NumOut, In(i)/Out(i) — inspect signatures
//   - IsVariadic
//   - reflect.MakeFunc — create a function at runtime
//   - MethodByName / Method(i) — call struct methods
//
// Run: make run-09-functions-methods

package main

import (
	"fmt"
	"reflect"
)

type Calculator struct{}

func (c Calculator) Add(a, b int) int         { return a + b }
func (c Calculator) Multiply(a, b int) int    { return a * b }
func (c Calculator) Greet(name string) string { return "Hello, " + name }

// Sum is a variadic function
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	// ------------------------------------------------------------------
	// 1. Inspecting a function's signature
	// ------------------------------------------------------------------
	fmt.Println("--- Function signature inspection ---")
	fnVal := reflect.ValueOf(Sum)
	fnType := fnVal.Type()
	fmt.Printf("%v\n", fnVal.Kind())                     // func
	fmt.Printf("%v\n", fnType.Kind())                    // func
	fmt.Printf("IsVariadic = %v\n", fnType.IsVariadic()) // true
	fmt.Printf("NumIn = %d\n", fnType.NumIn())           // 1
	fmt.Printf("NumOut = %d\n", fnType.NumOut())         // 1
	fmt.Printf("In(0) = %v\n", fnType.In(0))             // []int
	fmt.Printf("Out(0) = %v\n", fnType.Out(0))           // int

	// ------------------------------------------------------------------
	// 2. Calling a function with Call
	// ------------------------------------------------------------------
	fmt.Println("\n--- Calling a function ---")
	add := func(a, b int) int { return a + b }
	va := reflect.ValueOf(add)
	args := []reflect.Value{reflect.ValueOf(3), reflect.ValueOf(4)}
	results := va.Call(args)
	fmt.Printf("add(3, 4) = %v\n", results[0].Interface()) // 7

	// Calling with wrong arg count / type panics:
	// va.Call([]reflect.Value{reflect.ValueOf(3)}) // ⚠️ panics (wrong number of args)

	// ------------------------------------------------------------------
	// 3. Calling a variadic function (CallSlice)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Variadic call (CallSlice) ---")
	vsum := reflect.ValueOf(Sum)
	// Build a single slice argument for the variadic parameter
	sliceArg := reflect.ValueOf([]int{1, 2, 3, 4, 5}) // variadic argument counts as one input (see above)
	results2 := vsum.CallSlice([]reflect.Value{sliceArg})
	fmt.Printf("Sum(1,2,3,4,5) = %v\n", results2[0].Interface()) // 15

	// ------------------------------------------------------------------
	// 3b. Mixed normal + variadic parameters
	// ------------------------------------------------------------------
	fmt.Println("\n--- Mixed normal + variadic parameters ---")
	// sumWithPrefix has a normal param (prefix string) + variadic (numbers ...int)
	sumWithPrefix := func(prefix string, numbers ...int) {
		total := 0
		for _, n := range numbers {
			total += n
		}
		fmt.Printf("%s: %d\n", prefix, total)
	}

	vmixed := reflect.ValueOf(sumWithPrefix)
	vmixedType := vmixed.Type()

	// Inspect signature: variadic flag is on the function type, but In(i) shows slice type
	fmt.Printf("IsVariadic = %v\n", vmixedType.IsVariadic()) // true
	fmt.Printf("NumIn = %d\n", vmixedType.NumIn())           // 2 (string + []int)
	fmt.Printf("In(0) = %v (normal param)\n", vmixedType.In(0))
	fmt.Printf("In(1) = %v (variadic shows as slice)\n", vmixedType.In(1))

	// Approach 1: Call() — pass normal param + individual variadic elements
	fmt.Println("\nCall() with discrete variadic args:")
	argsCall := []reflect.Value{
		reflect.ValueOf("Total"),
		reflect.ValueOf(1),
		reflect.ValueOf(2),
		reflect.ValueOf(3),
		reflect.ValueOf(4),
	}
	vmixed.Call(argsCall) // Output: Total: 10

	// Approach 2: CallSlice() — pass normal param + single slice for variadic
	fmt.Println("CallSlice() with pre-built slice:")
	nums := []int{5, 10, 15}
	argsSlice := []reflect.Value{
		reflect.ValueOf("Slice total"),
		reflect.ValueOf(nums),
	}
	vmixed.CallSlice(argsSlice) // Output: Slice total: 30

	// Zero variadic args (Call with just the normal param)
	fmt.Println("Call() with zero variadic args:")
	vmixed.Call([]reflect.Value{reflect.ValueOf("Empty")}) // Output: Empty: 0

	// ------------------------------------------------------------------
	// 4. Calling methods on a struct
	// ------------------------------------------------------------------
	fmt.Println("\n--- Calling methods ---")
	vc := reflect.ValueOf(Calculator{})

	// MethodByName
	if mAdd := vc.MethodByName("Add"); mAdd.IsValid() {
		resAdd := mAdd.Call([]reflect.Value{reflect.ValueOf(10), reflect.ValueOf(20)})
		fmt.Printf("calc.Add(10, 20) = %v\n", resAdd[0].Interface()) // <- 30
	} else {
		fmt.Println("method Add not found")
	}

	if mGreet := vc.MethodByName("Greet"); mGreet.IsValid() {
		resGreet := mGreet.Call([]reflect.Value{reflect.ValueOf("Ada")})
		fmt.Printf("calc.Greet(\"Ada\") = %v\n", resGreet[0].Interface()) // <- Hello, Ada
	} else {
		fmt.Println("method Greet not found")
	}

	// Method by name (methods are sorted by name, so don't rely on index)
	if mMul := vc.MethodByName("Multiply"); mMul.IsValid() {
		resMul := mMul.Call([]reflect.Value{reflect.ValueOf(6), reflect.ValueOf(7)})
		fmt.Printf("calc.Multiply(6, 7) = %v\n", resMul[0].Interface()) // 42
	} else {
		fmt.Println("method Multiply not found")
	}

	// ------------------------------------------------------------------
	// 5. reflect.MakeFunc — create a function at runtime
	// ------------------------------------------------------------------
	fmt.Println("\n--- reflect.MakeFunc ---")
	// Create a func(int, int) int at runtime that adds its args
	addType := reflect.TypeFor[func(a, b int) int]()
	dynamicAdd := reflect.MakeFunc(addType, func(args []reflect.Value) []reflect.Value {
		a := int(args[0].Int()) // see note below
		b := int(args[1].Int())
		return []reflect.Value{reflect.ValueOf(a + b)}
	})
	fmt.Printf("dynamicAdd(100, 200) = %v\n",
		dynamicAdd.Call([]reflect.Value{reflect.ValueOf(100), reflect.ValueOf(200)})[0].Interface()) // 300

	// Note: .Int():    A built-in method on reflect.Value that extracts the
	//                  underlying integer. Because Go has different integer sizes (int8, int32,
	//                  int64), reflect always plays it safe and returns the largest one: int64.
	//        int(...): Converts that int64 down to a standard Go int so you can
	//                  use it normally in your code without type mismatch errors.
	//
	// Why int(args[0].Int()) is necessary
	//
	// Even on a 64-bit computer where int and int64 hold the exact same range of
	// numbers, Go treats them as completely different types. Go does not allow
	// automatic type conversion

	// MakeFunc with variadic
	printAllType := reflect.TypeFor[func(args ...string)]()
	printAll := reflect.MakeFunc(printAllType, func(args []reflect.Value) []reflect.Value {
		// args[0] is the variadic []string slice
		slice := args[0]
		for i := range slice.Len() {
			fmt.Print(slice.Index(i).String(), " ")
		}
		fmt.Println()
		return nil
	})
	fmt.Print("dynamic print: ")
	printAll.CallSlice([]reflect.Value{reflect.ValueOf([]string{"Go", "reflection", "is", "fun"})}) // Go reflection is fun

	// ------------------------------------------------------------------
	// 6. Calling a function via any (generic invocation helper)
	// ------------------------------------------------------------------
	fmt.Println("\n--- Generic invoke helper ---")
	result := Invoke(Calculator{}.Add, 21, 21)
	fmt.Printf("Calculator{}.Add(21, 21) = %v\n", result) // 42
}

// Invoke calls fn with the given arguments and returns the first result (or nil
// if none). Variadic functions work with individual arguments (Call builds the
// slice); passing a slice for a variadic parameter would require CallSlice.
// It panics on a nil/non-function or type/count mismatch.
func Invoke(fn any, args ...any) any {
	vf := reflect.ValueOf(fn)
	if vf.Kind() != reflect.Func || vf.IsNil() {
		panic("Invoke: not a function")
	}
	rv := make([]reflect.Value, len(args))
	for i, a := range args {
		rv[i] = reflect.ValueOf(a)
	}
	out := vf.Call(rv)
	if len(out) == 0 {
		return nil
	}
	return out[0].Interface()
}
