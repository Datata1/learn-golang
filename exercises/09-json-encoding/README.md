# 09 — JSON & encoding: struct tags, marshaling, custom codecs

Almost every Go service speaks JSON. `encoding/json` uses **struct tags** and
reflection to map Go structs to/from JSON. This exercise also touches custom
marshaling — the hook you reach for when the default isn't enough.

## Concepts in play

- **Struct tags**: `json:"name"` renames a field; `json:"name,omitempty"` drops it
  when empty; `json:"-"` excludes it. Only **exported** (capitalized) fields are
  marshaled — a classic beginner trap.
- **Marshal / Unmarshal**: `json.Marshal(v)` → `[]byte`; `json.Unmarshal(data, &v)`
  fills a struct (note the `&` — you pass a pointer so it can write).
- **Unknown / dynamic JSON**: `map[string]any` and type assertions when you don't
  control the shape. Note JSON numbers decode into `float64` by default.
- **Custom marshaling**: implement `MarshalJSON() ([]byte, error)` /
  `UnmarshalJSON([]byte) error` to control the wire format of a type — exactly the
  kind of thing you'll do for the capstone's protocol-adjacent types.

## Your task

In `json.go`:

1. Add struct tags to `User` so it round-trips as specified.
2. Implement `ToJSON` / `FromJSON`.
3. Implement `SumField` that pulls a numeric field out of arbitrary JSON.
4. Implement custom `MarshalJSON`/`UnmarshalJSON` for `Celsius` so it serializes as
   a string like `"21.5°C"`.

```
go test ./exercises/09-json-encoding/
```

## Hints

- `go doc encoding/json.Marshal` for the rules.
- For `SumField`, unmarshal into `[]map[string]any`, then type-assert the field to
  `float64`.
- For `Celsius.MarshalJSON`, build the string with `fmt.Sprintf` then
  `json.Marshal` *that string* (so it's properly quoted). For `UnmarshalJSON`,
  unmarshal into a string first, then `strings.TrimSuffix` the `°C` and
  `strconv.ParseFloat`.
