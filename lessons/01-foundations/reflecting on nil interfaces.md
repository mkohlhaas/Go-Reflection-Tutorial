# what does this do:fmt.Println( \\n--- Common Kinds --- ) showKind := func(x any) { fmt.Printf( %-15T -> Kind: %v\\n , x, reflect.TypeOf(x).Kind()) } showKind(int(0)) showKind(float64(0)) showKind( hello ) showKind(true) showKind(\[\]int{1, 2}) showKind(map\[string\]int{}) showKind(&struct{}{}) showKind(struct{}{}) showKind(func() {}) showKind(chan int(nil)) showKind(\[3\]int{1, 2, 3}) showKind(any(42))

> **Source:** [www.google.com](https://www.google.com/search?q=what+does+this+do%3Afmt.Println%28+%5Cn---+Common+Kinds+---+%29+showKind+%3A%3D+func%28x+any%29+%7B+fmt.Printf%28+%25-15T+-%3E+Kind%3A+%25v%5Cn+%2C+x%2C+reflect.TypeOf%28x%29.Kind%28%29%29+%7D+showKind%28int%280%29%29+showKind%28float64%280%29%29+showKind%28+hello+%29+showKind%28true%29+showKind%28%5B%5Dint%7B1%2C+2%7D%29+showKind%28map%5Bstring%5Dint%7B%7D%29+showKind%28%26struct%7B%7D%7B%7D%29+showKind%28struct%7B%7D%7B%7D%29+showKind%28func%28%29+%7B%7D%29+showKind%28chan+int%28nil%29%29+showKind%28%5B3%5Dint%7B1%2C+2%2C+3%7D%29+showKind%28any%2842%29%29&sca_esv=5d462937a6878ab8&sxsrf=AKL5yDi3t6PrHrD5RWNz_RFrS855Mv9WIA%3A1798524399420&source=chrome.ob&fbs=ACAhTvwdifjn2dKXmjtOfBxVFl_krzDywRAQ7AnJwU2t_4tv5TtufxRVtXxA05LR6JrNHAlWI-xxjxQaysZtqBLt6PjSS6RywlyJMdu9tmDNjW46C7E4O2WrukrfHg6wmK0JgUKOdVGv1NCd87aB6ajL505L2brVvfk4qIES0HxpH9In04eh1qMIUCaqZxenb6aFjaM2Ks2v&aep=1&ntc=1&cs=0&sa=X&ved=2ahUKEwj8v8m_-feYAxXGzwIHHdsuPWEQ2J8OegQIFxAD&atvm=2&biw=1391&bih=921&dpr=1&mstk=AUtExfCvoh-eaeIUb4RbfXVscnj3aNkGDPiG6aCCf4eIygTKivbdj6rUgOp-30GnAaHM5MCiefUIITGN8YJLTXUjWigUvYmlpK1HNFEMzz30DnxUZ_pcHImjuA10CdAAZY6Ws3QOlcXWkd2DgcSrJ8r_h2BMApKVqvsCk5McHWTAZtQt1GYpJdKCjixBvD5kLJRBnCeUnebVhrUp65a-NcU9uQFdVFfZLleGyDdD06JaNCUx0JEyWRR4ILRpt0XI2dImwYWXj8zAvOLy_xG2SrkrNW39EiB-dmHgA_7NIxvFzQkJrkOlVCvW8NGuyUXSRQwcAlYee72DufGBgg&csuir=1&mtid=ME4za-a-OYnvi-gP44qbmQc&udm=50)
> **Captured:** 2026-12-29
> **Mode:** clean

---

what does this do:fmt.Println( \\n--- Common Kinds --- ) showKind := func(x any) { fmt.Printf( %-15T -> Kind: %v\\n , x, reflect.TypeOf(x).Kind()) } showKind(int(0)) showKind(float64(0)) showKind( hello ) showKind(true) showKind(\[\]int{1, 2}) showKind(map\[string\]int{}) showKind(&struct{}{}) showKind(struct{}{}) showKind(func() {}) showKind(chan int(nil)) showKind(\[3\]int{1, 2, 3}) showKind(any(42))

### AI Mode reply for what does this do:fmt.Println( \\n--- Common Kinds --- ) showKind := func(x any) { fmt.Printf( %-15T -> Kind: %v\\n , x, reflect.TypeOf(x).Kind()) } showKind(int(0)) showKind(float64(0)) showKind( hello ) showKind(true) showKind(\[\]int{1, 2}) showKind(map\[string\]int{}) showKind(&struct{}{}) showKind(struct{}{}) showKind(func() {}) showKind(chan int(nil)) showKind(\[3\]int{1, 2, 3}) showKind(any(42))

This Go code **demonstrates the difference between a variable's concrete static type (`Type`) and its underlying data category (`Kind`)** using the standard `reflect` package.

How It Works

- **`showKind := func(x any)`**: Defines an anonymous helper function that accepts any value (`any` is an alias for `interface{}`).
- **`%-15T`**: A `fmt.Printf` format verb that prints the **exact Go type** of `x`, left-aligned to 15 characters.
- **`reflect.TypeOf(x).Kind()`**: Inspects `x` at runtime to find its underlying `reflect.Kind`—the fundamental building block category Go uses internally (like `slice`, `ptr`, or `struct`).

Output

*(Note: Because the snippet was pasted without quotation marks around the string literals, adding them back produces the following output)*:

text

```
--- Common Kinds ---
int             -> Kind: int
float64         -> Kind: float64
string          -> Kind: string
bool            -> Kind: bool
[]int           -> Kind: slice
map[string]int  -> Kind: map
*struct {}      -> Kind: ptr
struct {}       -> Kind: struct
func()          -> Kind: func
chan int        -> Kind: chan
[3]int          -> Kind: array
int             -> Kind: int
```

Use code with caution.

Key Takeaways

- **Underlying Categories**: While `[]int` and `[]string` are different *types*, they share the same *Kind* (`slice`). Similarly, `&struct{}{}` has the type `*struct {}` (a pointer to an empty struct), so its Kind is `ptr`.
- **Arrays vs. Slices**: `[3]int` has a fixed size, making its Kind `array`, whereas `[]int` is dynamically sized, making its Kind `slice`.
- **Interface Unwrapping**: Passing `any(42)` wraps the integer `42` inside an interface, but `reflect.TypeOf` looks past the interface wrapper to inspect the concrete value inside—resulting in `int` rather than `interface`.

Would you like to see:

How **`reflect.Kind`** is used to inspect custom type aliases (like `type MyInt int`)How to safely extract values using **`reflect.ValueOf`**Common pitfalls when reflecting on **`nil` interfaces**

Let me know what you're trying to build or debug!

Copied to clipboardFailed to copy to clipboard. Try again later.

## Shared

0 files

Show all

Manage your favorites

the first column prints the Types?

### AI Mode reply for the first column prints the Types?

==\[Highlight start\] **Yes, the first column prints the exact Go `Type`** of each value \[Highlight end\]== .

This happens because of the **`%-15T`** format verb in `fmt.Printf`:

- **`%T`** is Go's built-in formatting verb specifically designed to print the Go-syntax representation of a value's type (under the hood, the `fmt` package actually calls `reflect.TypeOf(x)` to get this string).
- **`-15`** simply pads the output with spaces on the right so the column is 15 characters wide, keeping the `->` arrows neatly aligned.

For example, if you define your own custom type like `type UserID int`, the first column (`%T`) will print **`main.UserID`** (its exact Type), while the second column (`Kind()`) will print **`int`** (what it actually is underneath).

Would you like to see:

A quick code example comparing **custom types** vs. **underlying kinds**How to inspect **struct fields and tags** using `reflect`

Let me know what you're exploring next!

Copied to clipboardFailed to copy to clipboard. Try again later.

## Shared (2)

0 files

Show all

Manage your favorites

Common pitfalls when reflecting on nil interfaces

### AI Mode reply for Common pitfalls when reflecting on nil interfaces

Reflecting on `nil` values in Go is a classic source of runtime panics because **Go distinguishes between a truly empty interface (`nil`) and an interface holding a typed `nil` pointer**.

1\. Calling `.Kind()` on a `nil` Interface Panics

If you pass an untyped `nil` (or an uninitialized `any` variable) into `reflect.TypeOf(x)`, it returns `nil`. Calling `.Kind()` on that result immediately crashes your program.

go

```
var x any = nil
t := reflect.TypeOf(x) // Returns nil!
// t.Kind()            // PANIC: runtime error: invalid memory address or nil pointer dereference
```

Use code with caution.

- **Fix:** Always check `if t == nil` (or `if !v.IsValid()` when using `reflect.ValueOf`) before calling `.Kind()`.

2\. Typed `nil` vs. Untyped `nil` (The "Non-Nil Nil" Trap)

If you assign a `nil` pointer to an `any` variable, the interface itself is **not** `nil`—it holds type metadata (`*int`) with a `nil` value.

go

```
var p *int = nil
var x any = p

fmt.Println(x == nil)             // false! (It has a concrete type: *int)
fmt.Println(reflect.TypeOf(x))    // *int
fmt.Println(reflect.ValueOf(x).IsNil()) // true
```

Use code with caution.

- **The Pitfall:** Standard `if x == nil` checks fail here. You have to use `reflect.ValueOf(x).IsNil()` to catch typed `nil` values.

3\. Calling `.IsNil()` on Non-Nillable Kinds Panics

Once you start using `.IsNil()` to catch typed `nil` pointers, you hit the next trap: **`.IsNil()` panics if called on a type that cannot be `nil`** (like an `int`, `string`, or `struct`).

go

```
v := reflect.ValueOf(42)
// v.IsNil() // PANIC: reflect: call of reflect.Value.IsNil on int Value
```

Use code with caution.

- **Fix:** Only call `.IsNil()` after verifying the `Kind` is one of the 6 nillable kinds in Go: **`chan`, `func`, `interface`, `map`, `ptr`, or `slice`**.

---

Safe Pattern for Checking Any `nil`

To safely check if *anything* passed as `any` is `nil` without panicking, combine all three checks:

go

```
func isNil(x any) bool {
    if x == nil {
        return true // Catches untyped nil
    }
    v := reflect.ValueOf(x)
    switch v.Kind() {
    case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
        return v.IsNil() // Safely catches typed nil
    }
    return false
}
```

Use code with caution.

Would you like to see:

How to **safely dereference pointers** (e.g., turning `*int` into `int`) using `reflect.Value.Elem()`A practical example of **writing a generic struct inspector** using these safety checks

Let me know what you're working on!

Copied to clipboardFailed to copy to clipboard. Try again later.

## Shared (3)

0 files

Show all

Manage your favorites

## Shared (4)

0 files
