# Lesson 6: Slices, Arrays, and Maps

**Run:** `make run-06-slices-arrays-maps`

## What you'll learn

- **Slices**: `reflect.MakeSlice`, `Len()`, `Cap()`, `Index(i)`, `SetIndex()`, `Append()`, `AppendSlice()`, `Copy()`, `Slice()` (re-slicing)
- **Arrays**: `reflect.ArrayOf`, fixed size, `Len()`, `Index()`, `SetIndex()`
- **Maps**: `reflect.MakeMap`, `MapKeys()`, `MapIndex(key)`, `SetMapIndex(key, val)`
- Deleting a map key: `SetMapIndex(key, reflect.Value{})`
- Missing-key test: `MapIndex` returns an invalid `Value` (`IsValid() == false`)
- Map iteration order is random (like Go maps)

## Key takeaway

Slices and maps obtained via `reflect.MakeSlice` / `reflect.MakeMap` are settable, so you can modify their elements. Map elements are settable but **not** addressable — you cannot take `&mp["key"]`.

## Gotchas

- `reflect.Copy(dst, src)` copies the smaller of the two lengths
- `reflect.Append` returns a **new** slice value (the underlying array may have been reallocated) — reassign the result
- Map elements obtained via `MapIndex` are settable only if the map itself is settable (obtained through a pointer)
- To delete a map key via reflection: `mp.SetMapIndex(key, reflect.Value{})` — setting to the zero `Value` removes the key
- Slice headers are copied by value when passed to `reflect.ValueOf` — use a pointer to modify the slice header itself (length/capacity)

## Example

```go
sl := reflect.MakeSlice(reflect.SliceOf(reflect.TypeOf(int(0))), 3, 5)
sl.Index(0).SetInt(10)
sl = reflect.Append(sl, reflect.ValueOf(40))
```
