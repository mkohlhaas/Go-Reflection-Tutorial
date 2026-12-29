# Go Reflect API Reference — Tutorial Usage

A complete list of every `reflect` function and method used across the 14 lessons, organized by category.

## Type inspection — `reflect.Type` methods

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Type.Kind()` | 01, 02 | Returns the kind category (Int, Struct, Slice, etc.) |
| `Type.Name()` | 02 | Returns the type's name (empty for unnamed types) |
| `Type.PkgPath()` | 02 | Returns the package path (empty for built-ins/unnamed) |
| `Type.String()` | 02 | String representation of the type |
| `Type.NumMethod()` | 02, 04 | Count of exported methods in the type's method set |
| `Type.Method(i)` | 02, 04 | Returns the i-th method as `reflect.Method` |
| `Type.MethodByName(name)` | 02, 04 | Looks up a method by name |
| `Type.Comparable()` | 02 | Whether values of this type are comparable with `==` |
| `Type.Implements(u)` | 02, 09 | Whether this type implements interface `u` |
| `Type.AssignableTo(u)` | 02, 08 | Whether a value of this type is assignable to type `u` |
| `Type.NumField()` | 04 | Count of struct fields |
| `Type.Field(i)` | 04 | Returns the i-th struct field as `reflect.StructField` |
| `Type.FieldByName(name)` | 04 | Looks up a struct field by name |
| `Type.FieldByIndex(index)` | 04 | Navigates nested/embedded fields by index path |

## Type creation — package-level `reflect` functions

| Function | Lesson | What it does |
|----------|--------|--------------|
| `reflect.TypeOf(x any)` | 01–14 | Extracts the dynamic `reflect.Type` from an `any` |
| `reflect.SliceOf(elem)` | 06, 11 | Creates a `[]T` type |
| `reflect.ArrayOf(len, elem)` | 06, 11 | Creates an `[n]T` type |
| `reflect.PtrTo(elem)` | 07, 11 | Creates a `*T` type |
| `reflect.MapOf(key, elem)` | 06, 11 | Creates a `map[K]V` type |
| `reflect.FuncOf(in, out, variadic)` | 08, 11 | Creates a func type |
| `reflect.ChanOf(dir, t)` | 10, 11 | Creates a channel type |
| `reflect.StructOf(fields)` | 11 | Creates a struct type from `[]reflect.StructField` |

## Value inspection — `reflect.Value` methods

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Kind()` | 01–14 | Returns the kind category |
| `Value.Type()` | 01–14 | Returns the `reflect.Type` |
| `Value.Interface()` | 03–14 | Returns the value as `any` (panics if not `CanInterface`) |
| `Value.IsValid()` | 03–14 | Whether the Value is non-zero |
| `Value.IsNil()` | 03 | Nil check for ptr/slice/map/chan/func/interface kinds |
| `Value.CanInterface()` | 03, 04, 14 | Whether `Interface()` is safe (unexported = false) |
| `Value.CanSet()` | 05 | Whether the value can be modified |
| `Value.CanAddr()` | 05 | Whether `Addr()` is safe |
| `Value.Elem()` | 05–09 | Dereferences a pointer or unwraps an interface |
| `Value.Addr()` | 05, 07 | Returns a pointer to the value |
| `Value.Pointer()` | 07 | Returns the address as `uintptr` |
| `Value.Int()` | 05–08, 14 | Gets an int64 from an int kind |
| `Value.Uint()` | 14 | Gets a uint64 from a uint kind |
| `Value.Float()` | 14 | Gets a float64 from a float kind |
| `Value.String()` | 03, 04, 08 | Gets a string from a string kind |
| `Value.Bool()` | 05 | Gets a bool from a bool kind |
| `Value.Bytes()` | 05 | Gets []byte from a slice kind |
| `Value.Field(i)` | 04–05, 14 | Returns the i-th field Value |
| `Value.FieldByName(name)` | 04–05, 14 | Returns a named field Value |
| `Value.FieldByIndex(index)` | 04 | Returns a nested field Value |
| `Value.Index(i)` | 05–06 | Returns slice/array element at i |
| `Value.MapIndex(key)` | 06 | Returns map value for key |
| `Value.Method(i)` | 08 | Returns the i-th method Value |
| `Value.MethodByName(name)` | 08–09 | Returns a named method Value |
| `Value.Len()` | 06, 10 | Length of slice/array/channel/string |
| `Value.Cap()` | 06, 10 | Capacity of slice/channel |

## Value modification — `reflect.Value` setters

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Set(x)` | 05 | Generic setter (types must match exactly) |
| `Value.SetInt(x)` | 05 | Sets an int kind |
| `Value.SetUint()` | 14 | Sets a uint kind |
| `Value.SetFloat(x)` | 05 | Sets a float kind |
| `Value.SetBool(x)` | 05 | Sets a bool kind |
| `Value.SetString(x)` | 05 | Sets a string kind |
| `Value.SetBytes(x)` | 05 | Sets a []byte kind |
| `Value.SetIndex(i, x)` | 06 | Sets slice/array element |
| `Value.SetMapIndex(key, val)` | 06 | Sets map entry (zero `Value` deletes key) |

## Slice operations

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Slice(i, j)` | 06 | Re-slices `v[i:j]` |
| `reflect.Append(v, x)` | 06 | Appends element(s) to a slice |
| `reflect.AppendSlice(v, s)` | 06 | Appends a slice to a slice |
| `reflect.Copy(dst, src)` | 06 | Copies src into dst, returns count |

## Channel operations

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Send(x)` | 10 | Sends on a channel |
| `Value.Recv()` | 10 | Receives from a channel (returns `Value, bool`) |
| `Value.TrySend(x)` | 10 | Non-blocking send (returns `bool`) |
| `Value.TryRecv()` | 10 | Non-blocking receive (returns `Value, bool`) |
| `reflect.Select(cases)` | 10 | Multi-channel select (returns `chosen, Value, bool`) |

## Function / method invocation

| Method | Lesson | What it does |
|--------|--------|--------------|
| `Value.Call(args)` | 08–09 | Calls a function/method with `[]reflect.Value` args |
| `Value.CallSlice(args)` | 08 | Calls a variadic function |
| `reflect.MakeFunc(typ, fn)` | 08, 11 | Creates a function value at runtime |

## Zero values / allocation

| Function | Lesson | What it does |
|----------|--------|--------------|
| `reflect.ValueOf(x any)` | 01–14 | Extracts `reflect.Value` from an `any` |
| `reflect.Zero(t)` | 03, 11 | Returns the zero value of type `t` |
| `reflect.New(t)` | 07, 11 | Allocates a zero value, returns `*t` as `reflect.Value` |

## `reflect.SelectCase` struct fields

| Field | Lesson | What it does |
|-------|--------|--------------|
| `SelectCase.Dir` | 10 | `SelectRecv`, `SelectSend`, or `SelectDefault` |
| `SelectCase.Chan` | 10 | The channel `reflect.Value` |
| `SelectCase.Send` | 10 | The value to send (for `SelectSend`) |

## `reflect.StructField` fields

| Field | Lesson | What it does |
|-------|--------|--------------|
| `StructField.Name` | 04, 11 | Field name |
| `StructField.Type` | 04, 11 | Field's `reflect.Type` |
| `StructField.Tag` | 04, 11 | Field's `reflect.StructTag` |
| `StructField.PkgPath` | 04, 11 | Empty = exported, non-empty = unexported |
| `StructField.Anonymous` | 04, 11 | Whether it's an embedded field |
| `StructField.Offset` | 04 | Byte offset within the struct |

## `reflect.StructTag` methods

| Method | Lesson | What it does |
|--------|--------|--------------|
| `StructTag.Get(key)` | 04 | Extracts a tag key's value (e.g. `json:"name"`) |

---

**Total:** ~50 distinct `reflect` functions and methods used across the 14 lessons.
