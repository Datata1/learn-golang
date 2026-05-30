// Package jsonx covers encoding/json: tags, (un)marshaling, custom codecs.
package jsonx

// User should marshal to exactly:
//
//	{"id":1,"name":"Ada"}          // when Email is empty and Internal is anything
//	{"id":1,"name":"Ada","email":"a@b.c"}  // when Email is set
//
// Requirements via struct tags:
//   - ID   -> "id"
//   - Name -> "name"
//   - Email -> "email", omitted when empty (omitempty)
//   - Internal -> never serialized
type User struct {
	ID       int
	Name     string
	Email    string
	Internal string
}

// ToJSON marshals v to compact JSON bytes.
func ToJSON(v any) ([]byte, error) {
	panic("TODO: implement ToJSON using json.Marshal")
}

// FromJSON unmarshals data into a User.
func FromJSON(data []byte) (User, error) {
	panic("TODO: implement FromJSON using json.Unmarshal (remember the &)")
}

// SumField parses data as a JSON array of objects and returns the sum of the
// numeric values found under the given field key. Missing or non-numeric values
// are skipped.
//
// Example: data = `[{"v":1},{"v":2.5},{"x":9}]`, field = "v" -> 3.5
func SumField(data []byte, field string) (float64, error) {
	panic("TODO: implement SumField using []map[string]any")
}

// Celsius is a temperature that serializes as a JSON string like "21.5°C".
type Celsius float64

// MarshalJSON encodes c as a quoted string, e.g. "21.5°C".
func (c Celsius) MarshalJSON() ([]byte, error) {
	panic("TODO: implement Celsius.MarshalJSON")
}

// UnmarshalJSON decodes a string like "21.5°C" back into a Celsius.
func (c *Celsius) UnmarshalJSON(data []byte) error {
	panic("TODO: implement Celsius.UnmarshalJSON")
}
