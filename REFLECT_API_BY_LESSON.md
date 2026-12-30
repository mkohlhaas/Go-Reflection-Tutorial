# Go Reflect API by Lesson

A lesson-ordered companion to [REFLECT_API.md](./REFLECT_API.md): every `reflect` function, method, and field used across the 15 lessons, grouped by lesson (including lesson tests).

## Quick index

| Lesson | Topic | APIs |
|--------|-------|-----:|
| [01](#lesson-01--foundations) | Foundations | 6 |
| [02](#lesson-02--nil-interface-pitfalls) | Nil Interface Pitfalls | 7 |
| [03](#lesson-03--inspecting-types) | Inspecting Types | 15 |
| [04](#lesson-04--inspecting-values) | Inspecting Values | 13 |
| [05](#lesson-05--structs-deep-dive) | Structs Deep Dive | 24 |
| [06](#lesson-06--settability--addressability) | Settability & Addressability | 21 |
| [07](#lesson-07--slices-arrays-and-maps) | Slices, Arrays, and Maps | 22 |
| [08](#lesson-08--pointers) | Pointers | 19 |
| [09](#lesson-09--functions-and-methods) | Functions and Methods | 20 |
| [10](#lesson-10--interfaces) | Interfaces | 13 |
| [11](#lesson-11--channels) | Channels | 20 |
| [12](#lesson-12--creating-types-at-runtime) | Creating Types at Runtime | 33 |
| [13](#lesson-13--the-three-laws-of-reflection) | The Three Laws of Reflection | 14 |
| [14](#lesson-14--performance--best-practices) | Performance & Best Practices | 10 |
| [15](#lesson-15--real-world-examples) | Real-World Examples | 34 |

## Lesson 01 — Foundations

**6 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.Kind()` | Type inspection | Returns the kind category (Int, Struct, Slice, etc.) |
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |

## Lesson 02 — Nil Interface Pitfalls

**7 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.Kind()` | Type inspection | Returns the kind category (Int, Struct, Slice, etc.) |
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |

## Lesson 03 — Inspecting Types

**15 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.Kind()` | Type inspection | Returns the kind category (Int, Struct, Slice, etc.) |
| `Type.Name()` | Type inspection | Returns the type's name (empty for unnamed types) |
| `Type.PkgPath()` | Type inspection | Returns the package path (empty for built-ins/unnamed) |
| `Type.String()` | Type inspection | String representation of the type |
| `Type.NumMethod()` | Type inspection | Count of exported methods in the type's method set |
| `Type.Method(i)` | Type inspection | Returns the i-th method as `reflect.Method` |
| `Type.Methods()` | Type inspection | Returns an iterator over each method in the type's method set |
| `Type.MethodByName(name)` | Type inspection | Looks up a method by name |
| `Type.Comparable()` | Type inspection | Whether values of this type are comparable with `==` |
| `Type.Implements(u)` | Type inspection | Whether this type implements interface `u` |
| `Type.AssignableTo(u)` | Type inspection | Whether a value of this type is assignable to type `u` |
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Method.Name` | `reflect.Method` fields | Method name |
| `Method.Type` | `reflect.Method` fields | Method signature as a `reflect.Type` |

## Lesson 04 — Inspecting Values

**13 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.AssignableTo(u)` | Type inspection | Whether a value of this type is assignable to type `u` |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanInterface()` | Value inspection | Whether `Interface()` is safe (unexported = false) |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `reflect.TypeAssert[T](v)` | Type assertion | Type-asserts a `reflect.Value` to `T`, returning `(T, bool)` (equivalent to `v.Interface().(T)`) |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.Zero(t)` | Value creation / allocation | Returns the zero value of type `t` |

## Lesson 05 — Structs Deep Dive

**24 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.NumMethod()` | Type inspection | Count of exported methods in the type's method set |
| `Type.Method(i)` | Type inspection | Returns the i-th method as `reflect.Method` |
| `Type.MethodByName(name)` | Type inspection | Looks up a method by name |
| `Type.NumField()` | Type inspection | Count of struct fields |
| `Type.Field(i)` | Type inspection | Returns the i-th struct field as `reflect.StructField` |
| `Type.FieldByName(name)` | Type inspection | Looks up a struct field by name |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.CanInterface()` | Value inspection | Whether `Interface()` is safe (unexported = false) |
| `Value.String()` | Value inspection | Gets a string from a string kind |
| `Value.Field(i)` | Value inspection | Returns the i-th field Value |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `Value.FieldByIndex(index)` | Value inspection | Returns a nested field Value |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `StructField.Name` | `reflect.StructField` fields | Field name |
| `StructField.Type` | `reflect.StructField` fields | Field's `reflect.Type` |
| `StructField.Tag` | `reflect.StructField` fields | Field's `reflect.StructTag` |
| `StructField.PkgPath` | `reflect.StructField` fields | Empty = exported, non-empty = unexported |
| `StructField.Anonymous` | `reflect.StructField` fields | Whether it's an embedded field |
| `StructField.Offset` | `reflect.StructField` fields | Byte offset within the struct |
| `StructField.Index` | `reflect.StructField` fields | Field index path used with `FieldByIndex` |
| `Method.Name` | `reflect.Method` fields | Method name |
| `Method.Type` | `reflect.Method` fields | Method signature as a `reflect.Type` |
| `StructTag.Get(key)` | `reflect.StructTag` methods | Extracts a tag key's value (e.g. `json:"name"`) |

## Lesson 06 — Settability & Addressability

**21 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.CanSet()` | Value inspection | Whether the value can be modified |
| `Value.CanAddr()` | Value inspection | Whether `Addr()` is safe |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.Addr()` | Value inspection | Returns a pointer to the value |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `Value.Index(i)` | Value inspection | Returns slice/array element at i |
| `Value.MapIndex(key)` | Value inspection | Returns map value for key |
| `Value.Set(x)` | Value modification | Generic setter (types must match exactly) |
| `Value.SetInt(x)` | Value modification | Sets an int kind |
| `Value.SetFloat(x)` | Value modification | Sets a float kind |
| `Value.SetBool(x)` | Value modification | Sets a bool kind |
| `Value.SetString(x)` | Value modification | Sets a string kind |
| `Value.SetMapIndex(key, val)` | Value modification | Sets map entry (zero `Value` deletes key) |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.MakeSlice(t, len, cap)` | Value creation / allocation | Creates a slice value of type `t` |
| `reflect.MakeMap(t)` | Value creation / allocation | Creates a map value of type `t` |

## Lesson 07 — Slices, Arrays, and Maps

**22 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `reflect.SliceOf(elem)` | Type creation | Creates a `[]T` type |
| `reflect.ArrayOf(len, elem)` | Type creation | Creates an `[n]T` type |
| `reflect.MapOf(key, elem)` | Type creation | Creates a `map[K]V` type |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.Index(i)` | Value inspection | Returns slice/array element at i |
| `Value.MapIndex(key)` | Value inspection | Returns map value for key |
| `Value.MapKeys()` | Value inspection | Returns a slice of all map keys as `[]reflect.Value` |
| `Value.Len()` | Value inspection | Length of slice/array/channel/string |
| `Value.Cap()` | Value inspection | Capacity of slice/channel |
| `Value.SetInt(x)` | Value modification | Sets an int kind |
| `Value.SetMapIndex(key, val)` | Value modification | Sets map entry (zero `Value` deletes key) |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.New(t)` | Value creation / allocation | Allocates a zero value, returns `*t` as `reflect.Value` |
| `reflect.MakeSlice(t, len, cap)` | Value creation / allocation | Creates a slice value of type `t` |
| `reflect.MakeMap(t)` | Value creation / allocation | Creates a map value of type `t` |
| `Value.Slice(i, j)` | Slice operations | Re-slices `v[i:j]` |
| `reflect.Append(v, x)` | Slice operations | Appends element(s) to a slice |
| `reflect.AppendSlice(v, s)` | Slice operations | Appends a slice to a slice |
| `reflect.Copy(dst, src)` | Slice operations | Copies src into dst, returns count |

## Lesson 08 — Pointers

**19 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `reflect.PointerTo(elem)` | Type creation | Creates a `*T` type (`PtrTo` in older Go versions) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanSet()` | Value inspection | Whether the value can be modified |
| `Value.CanAddr()` | Value inspection | Whether `Addr()` is safe |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.Addr()` | Value inspection | Returns a pointer to the value |
| `Value.Pointer()` | Value inspection | Returns the address as `uintptr` |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `Value.Set(x)` | Value modification | Generic setter (types must match exactly) |
| `Value.SetInt(x)` | Value modification | Sets an int kind |
| `Value.SetString(x)` | Value modification | Sets a string kind |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.New(t)` | Value creation / allocation | Allocates a zero value, returns `*t` as `reflect.Value` |

## Lesson 09 — Functions and Methods

**20 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.NumIn()` | Type inspection | Count of function parameters (a variadic parameter counts once) |
| `Type.NumOut()` | Type inspection | Count of function results |
| `Type.In(i)` | Type inspection | Returns the type of the i-th function parameter |
| `Type.Out(i)` | Type inspection | Returns the type of the i-th function result |
| `Type.IsVariadic()` | Type inspection | Whether the function type has a variadic final parameter |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.String()` | Value inspection | Gets a string from a string kind |
| `Value.Index(i)` | Value inspection | Returns slice/array element at i |
| `Value.MethodByName(name)` | Value inspection | Returns a named method Value |
| `Value.Len()` | Value inspection | Length of slice/array/channel/string |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `Value.Call(args)` | Function / method invocation | Calls a function/method with `[]reflect.Value` args |
| `Value.CallSlice(args)` | Function / method invocation | Calls a variadic function |
| `reflect.MakeFunc(typ, fn)` | Function / method invocation | Creates a function value at runtime |

## Lesson 10 — Interfaces

**13 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.Implements(u)` | Type inspection | Whether this type implements interface `u` |
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.String()` | Value inspection | Gets a string from a string kind |
| `Value.MethodByName(name)` | Value inspection | Returns a named method Value |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `Value.Call(args)` | Function / method invocation | Calls a function/method with `[]reflect.Value` args |

## Lesson 11 — Channels

**20 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `reflect.ChanOf(dir, t)` | Type creation | Creates a channel type |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.Len()` | Value inspection | Length of slice/array/channel/string |
| `Value.Cap()` | Value inspection | Capacity of slice/channel |
| `Value.Close()` | Value inspection | Closes a channel Value |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.MakeChan(t, size)` | Value creation / allocation | Creates a channel value of type `t` with buffer `size` |
| `Value.Send(x)` | Channel operations | Sends on a channel |
| `Value.Recv()` | Channel operations | Receives from a channel (returns `Value, bool`) |
| `Value.TrySend(x)` | Channel operations | Non-blocking send (returns `bool`) |
| `Value.TryRecv()` | Channel operations | Non-blocking receive (returns `Value, bool`) |
| `reflect.Select(cases)` | Channel operations | Multi-channel select (returns `chosen, Value, bool`) |
| `SelectCase.Dir` | `reflect.SelectCase` struct fields | `SelectRecv`, `SelectSend`, or `SelectDefault` |
| `SelectCase.Chan` | `reflect.SelectCase` struct fields | The channel `reflect.Value` |
| `SelectCase.Send` | `reflect.SelectCase` struct fields | The value to send (for `SelectSend`) |

## Lesson 12 — Creating Types at Runtime

**33 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.FieldByName(name)` | Type inspection | Looks up a struct field by name |
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `reflect.SliceOf(elem)` | Type creation | Creates a `[]T` type |
| `reflect.ArrayOf(len, elem)` | Type creation | Creates an `[n]T` type |
| `reflect.PointerTo(elem)` | Type creation | Creates a `*T` type (`PtrTo` in older Go versions) |
| `reflect.MapOf(key, elem)` | Type creation | Creates a `map[K]V` type |
| `reflect.FuncOf(in, out, variadic)` | Type creation | Creates a func type |
| `reflect.ChanOf(dir, t)` | Type creation | Creates a channel type |
| `reflect.StructOf(fields)` | Type creation | Creates a struct type from `[]reflect.StructField` |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.String()` | Value inspection | Gets a string from a string kind |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `Value.Index(i)` | Value inspection | Returns slice/array element at i |
| `Value.SetInt(x)` | Value modification | Sets an int kind |
| `Value.SetString(x)` | Value modification | Sets a string kind |
| `Value.SetMapIndex(key, val)` | Value modification | Sets map entry (zero `Value` deletes key) |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.Zero(t)` | Value creation / allocation | Returns the zero value of type `t` |
| `reflect.New(t)` | Value creation / allocation | Allocates a zero value, returns `*t` as `reflect.Value` |
| `reflect.MakeSlice(t, len, cap)` | Value creation / allocation | Creates a slice value of type `t` |
| `reflect.MakeMap(t)` | Value creation / allocation | Creates a map value of type `t` |
| `Value.Call(args)` | Function / method invocation | Calls a function/method with `[]reflect.Value` args |
| `reflect.MakeFunc(typ, fn)` | Function / method invocation | Creates a function value at runtime |
| `StructField.Name` | `reflect.StructField` fields | Field name |
| `StructField.Type` | `reflect.StructField` fields | Field's `reflect.Type` |
| `StructField.Tag` | `reflect.StructField` fields | Field's `reflect.StructTag` |
| `StructField.PkgPath` | `reflect.StructField` fields | Empty = exported, non-empty = unexported |
| `StructField.Anonymous` | `reflect.StructField` fields | Whether it's an embedded field |
| `StructTag.Get(key)` | `reflect.StructTag` methods | Extracts a tag key's value (e.g. `json:"name"`) |

## Lesson 13 — The Three Laws of Reflection

**14 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.AssignableTo(u)` | Type inspection | Whether a value of this type is assignable to type `u` |
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanInterface()` | Value inspection | Whether `Interface()` is safe (unexported = false) |
| `Value.CanSet()` | Value inspection | Whether the value can be modified |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `Value.Set(x)` | Value modification | Generic setter (types must match exactly) |
| `Value.SetInt(x)` | Value modification | Sets an int kind |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |

## Lesson 14 — Performance & Best Practices

**10 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `reflect.TypeOf(x any)` | Type creation | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.TypeFor[T]()` | Type creation | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanInterface()` | Value inspection | Whether `Interface()` is safe (unexported = false) |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.String()` | Value inspection | Gets a string from a string kind |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |

## Lesson 15 — Real-World Examples

**34 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `Type.Kind()` | Type inspection | Returns the kind category (Int, Struct, Slice, etc.) |
| `Type.AssignableTo(u)` | Type inspection | Whether a value of this type is assignable to type `u` |
| `Type.NumField()` | Type inspection | Count of struct fields |
| `Type.Field(i)` | Type inspection | Returns the i-th struct field as `reflect.StructField` |
| `Type.FieldByName(name)` | Type inspection | Looks up a struct field by name |
| `Type.Elem()` | Type inspection | Returns the element type of a slice/array/chan/map/pointer/interface type |
| `Type.NumIn()` | Type inspection | Count of function parameters (a variadic parameter counts once) |
| `Type.In(i)` | Type inspection | Returns the type of the i-th function parameter |
| `Type.IsVariadic()` | Type inspection | Whether the function type has a variadic final parameter |
| `Value.Kind()` | Value inspection | Returns the kind category |
| `Value.Type()` | Value inspection | Returns the `reflect.Type` |
| `Value.Interface()` | Value inspection | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | Value inspection | Whether the Value is non-zero |
| `Value.IsNil()` | Value inspection | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanInterface()` | Value inspection | Whether `Interface()` is safe (unexported = false) |
| `Value.Elem()` | Value inspection | Dereferences a pointer or unwraps an interface |
| `Value.Int()` | Value inspection | Gets an int64 from an int kind |
| `Value.Uint()` | Value inspection | Gets a uint64 from a uint kind |
| `Value.Float()` | Value inspection | Gets a float64 from a float kind |
| `Value.String()` | Value inspection | Gets a string from a string kind |
| `Value.Field(i)` | Value inspection | Returns the i-th field Value |
| `Value.FieldByName(name)` | Value inspection | Returns a named field Value |
| `Value.Index(i)` | Value inspection | Returns slice/array element at i |
| `Value.MethodByName(name)` | Value inspection | Returns a named method Value |
| `Value.Len()` | Value inspection | Length of slice/array/channel/string |
| `reflect.ValueOf(x any)` | Value creation / allocation | Extracts `reflect.Value` from an `any` |
| `reflect.Zero(t)` | Value creation / allocation | Returns the zero value of type `t` |
| `Value.Call(args)` | Function / method invocation | Calls a function/method with `[]reflect.Value` args |
| `reflect.DeepEqual(x, y)` | Comparison helper | Deep equality comparison used in Lesson 15 assertions |
| `StructField.Name` | `reflect.StructField` fields | Field name |
| `StructField.Type` | `reflect.StructField` fields | Field's `reflect.Type` |
| `StructField.Tag` | `reflect.StructField` fields | Field's `reflect.StructTag` |
| `StructField.PkgPath` | `reflect.StructField` fields | Empty = exported, non-empty = unexported |
| `StructTag.Get(key)` | `reflect.StructTag` methods | Extracts a tag key's value (e.g. `json:"name"`) |
