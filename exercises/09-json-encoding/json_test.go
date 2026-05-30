package jsonx

import (
	"encoding/json"
	"math"
	"testing"
)

func TestUserMarshal_OmitEmpty(t *testing.T) {
	u := User{ID: 1, Name: "Ada", Internal: "secret"}
	got, err := ToJSON(u)
	if err != nil {
		t.Fatalf("ToJSON error: %v", err)
	}
	if string(got) != `{"id":1,"name":"Ada"}` {
		t.Errorf("ToJSON = %s; want {\"id\":1,\"name\":\"Ada\"} (omitempty/exclude tags?)", got)
	}
}

func TestUserMarshal_WithEmail(t *testing.T) {
	u := User{ID: 2, Name: "Alan", Email: "a@b.c"}
	got, _ := ToJSON(u)
	if string(got) != `{"id":2,"name":"Alan","email":"a@b.c"}` {
		t.Errorf("ToJSON = %s; want id/name/email", got)
	}
}

func TestFromJSON(t *testing.T) {
	u, err := FromJSON([]byte(`{"id":7,"name":"Grace","email":"g@h.i"}`))
	if err != nil {
		t.Fatalf("FromJSON error: %v", err)
	}
	if u.ID != 7 || u.Name != "Grace" || u.Email != "g@h.i" {
		t.Errorf("FromJSON = %+v; want {7 Grace g@h.i ...}", u)
	}
}

func TestSumField(t *testing.T) {
	data := []byte(`[{"v":1},{"v":2.5},{"x":9},{"v":3}]`)
	got, err := SumField(data, "v")
	if err != nil {
		t.Fatalf("SumField error: %v", err)
	}
	if math.Abs(got-6.5) > 1e-9 {
		t.Errorf("SumField = %v; want 6.5", got)
	}
}

func TestCelsiusRoundTrip(t *testing.T) {
	c := Celsius(21.5)
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	if string(b) != `"21.5°C"` {
		t.Errorf("Marshal(Celsius) = %s; want \"21.5°C\"", b)
	}

	var back Celsius
	if err := json.Unmarshal([]byte(`"30°C"`), &back); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if math.Abs(float64(back)-30) > 1e-9 {
		t.Errorf("Unmarshal = %v; want 30", float64(back))
	}
}
