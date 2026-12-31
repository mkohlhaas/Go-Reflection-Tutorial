# Lesson 14: Performance & Best Practices

**Run:** `make run-14-best-practices`

## What you'll learn

- Reflection is significantly slower than direct access (the example timing loop shows ~30x slower; proper benchmarks can show an even larger gap)
- Cache `reflect.Type` values for repeated comparisons — they're comparable and safe to reuse
- Check `CanSet()` before `Set*`, `CanInterface()` before `Interface()`, `IsValid()` before using results
- Use `reflect.ValueOf(&x).Elem()` to obtain settable values
- Recover from panics when reflecting on untrusted input
- Avoid `unsafe.Pointer` unless absolutely necessary
- Prefer `go generate` / code generation over reflection for boilerplate
- Prefer generics (Go 1.18+) over reflection when possible

## What's included

- A direct-vs-reflection benchmark showing the cost difference
- A type registry that uses reflection once at registration time, then does fast `reflect.Type` map lookups
- A `SafeField` helper that recovers from reflection panics and reads string fields safely

## Key takeaway

Use reflection sparingly — at registration/initialization time, not in hot paths. Cache type information, validate before mutating, and consider code generation or generics as alternatives.

## Benchmark results (example)

The program prints a quick timing comparison to illustrate the difference. For
proper Go benchmarks, run:

```bash
go test -bench=. ./lessons/14-best-practices
```

On this machine, 10 million iterations:

| Approach | Time |
|----------|------|
| Direct field access | ~28 ms |
| Reflection | ~900 ms |

That's roughly **30x slower** in this illustrative loop. The `testing.B`
benchmarks can show a larger ratio (commonly >100x) because the direct call can
be inlined. Your numbers will vary, but reflection is never free.

## When to use this

Reserve reflection for boundaries and setup work:

- Registering types, handlers, or validators once at startup, then using cached `reflect.Type` values
- Generic adapters over external data where concrete types are unknown until runtime
- Debugging tricky cases where panic recovery is needed around untrusted input

Avoid it in hot loops, tight serialization paths, or places generics/code generation can express the same logic.

## Decision checklist

Before reaching for reflection, ask:

1. Can I use generics instead? (Go 1.18+)
2. Can I use `go generate` / code generation?
3. Is this in a hot path? If yes, avoid reflection.
4. Am I just comparing types? Cache `reflect.Type` once and reuse it.
5. Do I need to modify values? Remember the settability rules from Lesson 5.

## Best practices checklist

- [ ] Prefer concrete code / generics over reflection in hot paths
- [ ] Cache `reflect.Type` values for repeated comparisons
- [ ] Check `CanSet()` before `Set*`, `CanInterface()` before `Interface()`
- [ ] Check `IsValid()` before using the result of `FieldByName` / `MapIndex` / `MethodByName`
- [ ] Use `reflect.ValueOf(&x).Elem()` to obtain settable values
- [ ] Recover from panics when reflecting on untrusted input
- [ ] Avoid `unsafe.Pointer` unless you truly need it
- [ ] Consider `go generate` / codegen instead of reflection for boilerplate

## Example

```go
// Cache once, reuse many times
var userType = reflect.TypeFor[User]()

func IsUser(v any) bool {
    return reflect.TypeOf(v) == userType
}
```
