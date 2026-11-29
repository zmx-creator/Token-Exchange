package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// /status is the only thing the demo page reads about the cluster, so it is the
// seam worth testing: whatever the page shows as N, f_max, f or the outcome of a
// round has to come from the cluster itself. A page that derives those numbers on
// its own can display a bound the cluster does not enforce.
func statusOf(t *testing.T, node *Node) map[string]interface{} {
	t.Helper()
	recorder := httptest.NewRecorder()
	node.handleStatus(recorder, httptest.NewRequest(http.MethodGet, "/status", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status handler returned %v, want 200", recorder.Code)
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("status payload is not JSON: %v", err)
	}
	return payload
}

// number reads one numeric field out of the payload.
func number(t *testing.T, payload map[string]interface{}, field string) int {
	t.Helper()
	value, ok := payload[field]
	if !ok {
		t.Fatalf("status payload has no %q field, so the page cannot show it", field)
	}
	asNumber, ok := value.(float64)
	if !ok {
		t.Fatalf("status field %q is %T, want a number", field, value)
	}
	return int(asNumber)
}

// The page prints N and f_max straight from this payload, and f_max is the number
// the reviewer was told the experiment exercises, so both must agree with what the
// cluster enforces (QBC_JSAC.tex L382).
func TestStatusReportsTheClusterOwnFaultToleranceNumbers(t *testing.T) {
	node := newCluster(5, 1)
	payload := statusOf(t, node)

	if got := number(t, payload, "n"); got != 5 {
		t.Errorf("n = %v, want the 5 user nodes; the CA is excluded", got)
	}
	if got := number(t, payload, "f_max"); got != node.fMax() {
		t.Errorf("f_max = %v, want fMax() = %v", got, node.fMax())
	}
	if got := number(t, payload, "injected"); got != 1 {
		t.Errorf("injected = %v, want 1", got)
	}
	faults.clear()
}

// Whether the precondition holds is a property of the cluster, not of the page:
// at f = 4 the demo has to say the premise fails, and saying it needs the number,
// not a second copy of the arithmetic.
func TestStatusReportsWhetherThePreconditionHolds(t *testing.T) {
	cases := []struct {
		injected int
		holds    bool
		honest   int
	}{
		{0, true, 5},
		{3, true, 2},
		{4, false, 1},
	}
	for _, c := range cases {
		node := newCluster(5, c.injected)
		payload := statusOf(t, node)

		premise, ok := payload["premise_holds"].(bool)
		if !ok {
			t.Fatalf("premise_holds is %v, want a boolean", payload["premise_holds"])
		}
		if premise != c.holds {
			t.Errorf("f=%v: premise_holds = %v, want %v", c.injected, premise, c.holds)
		}
		if got := number(t, payload, "honest_participants"); got != c.honest {
			t.Errorf("f=%v: honest_participants = %v, want %v", c.injected, got, c.honest)
		}
	}
	faults.clear()
}

// The CA is never a fault candidate and never counted, so the page cannot be
// tricked into showing a scenario the theory does not cover.
func TestStatusNeverCountsTheCAAsAParticipant(t *testing.T) {
	node := newCluster(5, 0)
	payload := statusOf(t, node)

	if got := number(t, payload, "ca_id"); got != 5 {
		t.Errorf("ca_id = %v, want 5, the last table entry", got)
	}
	if got := number(t, payload, "n"); got != 5 {
		t.Errorf("n = %v, want 5 user nodes, not 6 entries of the table", got)
	}
	if got := number(t, payload, "honest_backups"); got != 4 {
		t.Errorf("honest_backups = %v, want the 4 backups", got)
	}
}
