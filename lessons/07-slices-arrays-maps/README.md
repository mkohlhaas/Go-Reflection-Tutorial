# Lesson 7: Slices, Arrays, and Maps

**Run:** `make run-07-slices-arrays-maps`

## What you'll learn

- **Slices**: `reflect.MakeSlice`, `Len()`, `Cap()`, `Index(i)`, `SetIndex()`, `Append()`, `AppendSlice()`, `Copy()`, `Slice()` (re-slicing)
- **Arrays**: `reflect.ArrayOf`, fixed size, `Len()`, `Index()`, `SetIndex()`
- **Maps**: `reflect.MakeMap`, `MapKeys()`, `MapIndex(key)`, `SetMapIndex(key, val)`
- Deleting a map key: `SetMapIndex(key, reflect.Value{})`
- Missing-key test: `MapIndex` returns an invalid `Value` (`IsValid() == false`)
- Map iteration order is random (like Go maps)

## Key takeaway

Elements of a slice from `reflect.MakeSlice` are addressable and settable via `Index(i)` (the slice `Value` itself is not settable). Maps from `reflect.MakeMap` are mutated with `SetMapIndex`; `MapIndex` results are neither settable nor addressable.

## Gotchas

- `reflect.Copy(dst, src)` copies the smaller of the two lengths
- `reflect.Append` returns a **new** slice value (the underlying array may have been reallocated) — reassign the result
- Map elements obtained via `MapIndex` are **not** settable (and not addressable) — mutate the map with `SetMapIndex`
- To delete a map key via reflection: `mp.SetMapIndex(key, reflect.Value{})` — setting to the zero `Value` removes the key
- Slice headers are copied by value when passed to `reflect.ValueOf` — use a pointer to modify the slice header itself (length/capacity)

## Example

```go
sl := reflect.MakeSlice(reflect.SliceOf(reflect.TypeFor[int]()), 3, 5) // [0 0 0]
sl.Index(0).SetInt(10)                                                 // [10 0 0]
sl = reflect.Append(sl, reflect.ValueOf(40))                           // [10 0 0 40]
```
