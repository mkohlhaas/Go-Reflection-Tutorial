# Go Reflect API Reference — Tutorial Usage

A complete list of every `reflect` function and method used across the 15 lessons (including lesson tests), organized by category.

See [REFLECT_API_BY_LESSON.md](./REFLECT_API_BY_LESSON.md) for the same API reference ordered by lesson.

## Type inspection — `reflect.Type` methods

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Type.Kind()` | 01, 02, 03, 15 | Returns the kind category (Int, Struct, Slice, etc.) |
| `Type.Name()` | 03 | Returns the type's name (empty for unnamed types) |
| `Type.PkgPath()` | 03 | Returns the package path (empty for built-ins/unnamed) |
| `Type.String()` | 03 | String representation of the type |
| `Type.NumMethod()` | 03, 05 | Count of exported methods in the type's method set |
| `Type.Method(i)` | 03, 05 | Returns the i-th method as `reflect.Method` |
| `Type.Methods()` | 03 | Returns an iterator over each method in the type's method set |
| `Type.MethodByName(name)` | 03, 05 | Looks up a method by name |
| `Type.Comparable()` | 03 | Whether values of this type are comparable with `==` |
| `Type.Implements(u)` | 03, 10 | Whether this type implements interface `u` |
| `Type.AssignableTo(u)` | 03, 04, 13, 15 | Whether a value of this type is assignable to type `u` |
| `Type.NumField()` | 05, 15 | Count of struct fields |
| `Type.Field(i)` | 05, 15 | Returns the i-th struct field as `reflect.StructField` |
| `Type.FieldByName(name)` | 05, 12, 15 | Looks up a struct field by name |
| `Type.Elem()` | 15 | Returns the element type of a slice/array/chan/map/pointer/interface type |
| `Type.NumIn()` | 09, 15 | Count of function parameters (a variadic parameter counts once) |
| `Type.NumOut()` | 09 | Count of function results |
| `Type.In(i)` | 09, 15 | Returns the type of the i-th function parameter |
| `Type.Out(i)` | 09 | Returns the type of the i-th function result |
| `Type.IsVariadic()` | 09, 15 | Whether the function type has a variadic final parameter |

## Type creation — package-level `reflect` functions

| Function | Lesson | What it does |
|----------|--------|--------------|
| `reflect.TypeOf(x any)` | 01–03, 10, 12–14 | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.TypeFor[T]()` | 02–12, 14 | Returns the `reflect.Type` for type parameter `T` directly (Go 1.22+) |
| `reflect.SliceOf(elem)` | 07, 12 | Creates a `[]T` type |
| `reflect.ArrayOf(len, elem)` | 07, 12 | Creates an `[n]T` type |
| `reflect.PointerTo(elem)` | 08, 12 | Creates a `*T` type (`PtrTo` in older Go versions) |
| `reflect.MapOf(key, elem)` | 07, 12 | Creates a `map[K]V` type |
| `reflect.FuncOf(in, out, variadic)` | 12 | Creates a func type |
| `reflect.ChanOf(dir, t)` | 11, 12 | Creates a channel type |
| `reflect.StructOf(fields)` | 12 | Creates a struct type from `[]reflect.StructField` |

## Value inspection — `reflect.Value` methods

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Kind()` | 01, 02, 04, 06, 08, 09, 10, 11, 13, 14, 15 | Returns the kind category |
| `Value.Type()` | 04, 06, 08, 09, 10, 11, 12, 13, 15 | Returns the `reflect.Type` |
| `Value.Interface()` | 01, 04, 05, 07, 08, 09, 10, 11, 12, 13, 15 | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | 01, 02, 04, 06, 07, 08, 09, 10, 11, 13, 14, 15 | Whether the Value is non-zero |
| `Value.IsNil()` | 02, 04, 08, 09, 10, 13, 14, 15 | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanInterface()` | 04, 05, 13, 14, 15 | Whether `Interface()` is safe (unexported = false) |
| `Value.CanSet()` | 06, 08, 13 | Whether the value can be modified |
| `Value.CanAddr()` | 06, 08 | Whether `Addr()` is safe |
| `Value.Elem()` | 06, 07, 08, 10, 12, 13, 14, 15 | Dereferences a pointer or unwraps an interface |
| `Value.Addr()` | 06, 08 | Returns a pointer to the value |
| `Value.Pointer()` | 08 | Returns the address as `uintptr` |
| `Value.Int()` | 04, 06, 08, 09, 11, 12, 15 | Gets an int64 from an int kind |
| `Value.Uint()` | 15 | Gets a uint64 from a uint kind |
| `Value.Float()` | 15 | Gets a float64 from a float kind |
| `Value.String()` | 05, 09, 10, 12, 14, 15 | Gets a string from a string kind |
| `Value.Field(i)` | 05, 15 | Returns the i-th field Value |
| `Value.FieldByName(name)` | 04, 05, 06, 08, 12, 13, 14, 15 | Returns a named field Value |
| `Value.FieldByIndex(index)` | 05 | Returns a nested field Value |
| `Value.Index(i)` | 06, 07, 09, 12, 15 | Returns slice/array element at i |
| `Value.MapIndex(key)` | 06, 07 | Returns map value for key |
| `Value.MapKeys()` | 07 | Returns a slice of all map keys as `[]reflect.Value` |
| `Value.MethodByName(name)` | 09, 10, 15 | Returns a named method Value |
| `Value.Len()` | 07, 09, 11, 15 | Length of slice/array/channel/string |
| `Value.Cap()` | 07, 11 | Capacity of slice/channel |
| `Value.Close()` | 11 | Closes a channel Value |

## Type assertion — package-level `reflect` function

| Function | Lesson | What it does |
|----------|--------|--------------|
| `reflect.TypeAssert[T](v)` | 04 | Type-asserts a `reflect.Value` to `T`, returning `(T, bool)` (equivalent to `v.Interface().(T)`) |

## Value modification — `reflect.Value` setters

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Set(x)` | 06, 08, 13 | Generic setter (types must match exactly) |
| `Value.SetInt(x)` | 06, 07, 08, 12, 13 | Sets an int kind |
| `Value.SetFloat(x)` | 06 | Sets a float kind |
| `Value.SetBool(x)` | 06 | Sets a bool kind |
| `Value.SetString(x)` | 06, 08, 12 | Sets a string kind |
| `Value.SetMapIndex(key, val)` | 06, 07, 12 | Sets map entry (zero `Value` deletes key) |

## Value creation / allocation — package-level `reflect` functions

| Function | Lesson | What it does |
|----------|--------|--------------|
| `reflect.ValueOf(x any)` | 01, 02, 04–15 | Extracts `reflect.Value` from an `any` |
| `reflect.Zero(t)` | 04, 12, 15 | Returns the zero value of type `t` |
| `reflect.New(t)` | 07, 08, 12 | Allocates a zero value, returns `*t` as `reflect.Value` |
| `reflect.MakeSlice(t, len, cap)` | 06, 07, 12 | Creates a slice value of type `t` |
| `reflect.MakeMap(t)` | 06, 07, 12 | Creates a map value of type `t` |
| `reflect.MakeChan(t, size)` | 11 | Creates a channel value of type `t` with buffer `size` |

## Slice operations

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Slice(i, j)` | 07 | Re-slices `v[i:j]` |
| `reflect.Append(v, x)` | 07 | Appends element(s) to a slice |
| `reflect.AppendSlice(v, s)` | 07 | Appends a slice to a slice |
| `reflect.Copy(dst, src)` | 07 | Copies src into dst, returns count |

## Channel operations

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Send(x)` | 11 | Sends on a channel |
| `Value.Recv()` | 11 | Receives from a channel (returns `Value, bool`) |
| `Value.TrySend(x)` | 11 | Non-blocking send (returns `bool`) |
| `Value.TryRecv()` | 11 | Non-blocking receive (returns `Value, bool`) |
| `reflect.Select(cases)` | 11 | Multi-channel select (returns `chosen, Value, bool`) |

## Function / method invocation

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Call(args)` | 09, 10, 12, 15 | Calls a function/method with `[]reflect.Value` args |
| `Value.CallSlice(args)` | 09 | Calls a variadic function |
| `reflect.MakeFunc(typ, fn)` | 09, 12 | Creates a function value at runtime |

## Comparison helper — package-level `reflect` function

| Function | Lesson | What it does |
|----------|--------|--------------|
| `reflect.DeepEqual(x, y)` | 15 (tests) | Deep equality comparison used in Lesson 15 assertions |

## `reflect.SelectCase` struct fields

| Field | Lesson | What it does |
|-------|--------|--------------|
| `SelectCase.Dir` | 11 | `SelectRecv`, `SelectSend`, or `SelectDefault` |
| `SelectCase.Chan` | 11 | The channel `reflect.Value` |
| `SelectCase.Send` | 11 | The value to send (for `SelectSend`) |

## `reflect.StructField` fields

| Field | Lesson | What it does |
|-------|--------|--------------|
| `StructField.Name` | 05, 12, 15 | Field name |
| `StructField.Type` | 05, 12, 15 | Field's `reflect.Type` |
| `StructField.Tag` | 05, 12, 15 | Field's `reflect.StructTag` |
| `StructField.PkgPath` | 05, 12, 15 | Empty = exported, non-empty = unexported |
| `StructField.Anonymous` | 05, 12 | Whether it's an embedded field |
| `StructField.Offset` | 05 | Byte offset within the struct |
| `StructField.Index` | 05 | Field index path used with `FieldByIndex` |

## `reflect.Method` fields

| Field | Lesson | What it does |
|-------|--------|--------------|
| `Method.Name` | 03, 05 | Method name |
| `Method.Type` | 03, 05 | Method signature as a `reflect.Type` |

## `reflect.StructTag` methods

| Method | Lesson | What it does |
|--------|--------|--------------|
| `StructTag.Get(key)` | 05, 12, 15 | Extracts a tag key's value (e.g. `json:"name"`) |

---

**Total:** 81 distinct `reflect` functions and methods used across the 15 lessons.
