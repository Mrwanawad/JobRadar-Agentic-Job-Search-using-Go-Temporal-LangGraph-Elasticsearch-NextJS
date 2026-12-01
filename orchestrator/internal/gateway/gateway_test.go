package gateway

import (
	"encoding/json"
	"testing"
)

func TestProgressIsNeverWipedByAMissedQuery(t *testing.T) {
	if knownProgress(json.RawMessage("{}")) != nil {
		t.Fatal("the empty placeholder is not progress")
	}
	real := json.RawMessage(`{"fetched":3}`)
	if string(knownProgress(real)) != string(real) {
		t.Fatal("stored progress must be served")
	}
	cases := []struct {
		name       string
		status     string
		prog       json.RawMessage
		sentBefore bool
		want       bool
	}{
		{"first message", "running", nil, false, true},
		{"missed query mid-run", "running", nil, true, false},
		{"live progress", "running", real, true, true},
		{"final state", "failed", nil, true, true},
	}
	for _, c := range cases {
		if got := worthSending(c.status, c.prog, c.sentBefore); got != c.want {
			t.Errorf("%s: worthSending = %v, want %v", c.name, got, c.want)
		}
	}
}
