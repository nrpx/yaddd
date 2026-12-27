package pdd

import (
	"encoding/json"
	"testing"
)

func TestIntegerFields(t *testing.T) {
	for _, raw := range []string{"42", "\"42\""} {
		var value PddInt
		if err := json.Unmarshal([]byte(raw), &value); err != nil || value.Val != 42 {
			t.Fatalf("unexpected result for %s: %+v, %v", raw, value, err)
		}
	}
	var invalid PddInt
	if json.Unmarshal([]byte("\"x\""), &invalid) == nil {
		t.Fatal("invalid integer accepted")
	}
}
