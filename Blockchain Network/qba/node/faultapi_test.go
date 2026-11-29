package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// /fault is the only way the operator puts a Byzantine node into the cluster, so
// it is the seam that decides what the demo is entitled to claim. Three rules the
// revision rests on are enforced here and nowhere else:
//
//   * The CA cannot be injected. N > f+1 is derived with the CA honest
//     (QBC_JSAC.tex L382, "two honest participants (excluding the CA)"), so a
//     malicious CA would void every fault-tolerance statement in the paper. The
//     page states the assumption in words; the orderer has to hold the line.
//   * There are exactly two fault forms, the two the theory analyses:
//     protocol_description.pdf sec. IV.A for an unfaithful commander, sec. IV.B
//     with FIG.21 for a forging lieutenant. Silence is not offered, because every
//     node has to answer or the circular collection stops for everybody.
//   * Each form belongs to the role that can perform it: only the commander
//     distributes distinct values, only a lieutenant forwards a gathered packet.

// faultPost sends one injection request and returns the status code plus the armed
// map the orderer answers with. fanout=0 keeps the test to one process; relaying
// is observed through the reply rather than by shouting at six ports.
func faultPost(t *testing.T, node *Node, query string) (int, map[string]string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	node.handleFault(recorder, httptest.NewRequest(http.MethodPost, "/fault?"+query, nil))

	var payload struct {
		Faults map[string]string `json:"faults"`
	}
	if recorder.Code == http.StatusOK {
		if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
			t.Fatalf("injection answer is not JSON: %v (%v)", err, recorder.Body)
		}
	}
	return recorder.Code, payload.Faults
}

// The CA is a node like any other on the network, so a request naming it has to be
// refused rather than accepted and then ignored: an answer of ok would let the
// page show a scenario the theory cannot support.
func TestTheCARefusesToBeInjected(t *testing.T) {
	node := fiveCluster()
	ca := node.GetCAID()

	for _, mode := range []string{FaultTamper, FaultEquivocate} {
		code, armed := faultPost(t, node, "node="+strconv.Itoa(int(ca))+"&mode="+mode+"&fanout=0")
		if code != http.StatusBadRequest {
			t.Errorf("injecting the CA with %v: status %v, want 400", mode, code)
		}
		if faults.isInjected(ca) {
			t.Errorf("the CA is armed with %v after the request was refused", mode)
		}
		if len(armed) != 0 {
			t.Errorf("a refused request still reports armed nodes %v, want none", armed)
		}
	}
	faults.clear()
}

// The count the page slides over is the cluster's own registry, so a node armed
// through the API has to show up in it, and no other node may.
func TestInjectionArmsExactlyTheNodeNamed(t *testing.T) {
	node := fiveCluster()

	code, armed := faultPost(t, node, "node=2&mode="+FaultTamper+"&fanout=0")
	if code != http.StatusOK {
		t.Fatalf("status %v, want 200", code)
	}
	if got := node.faultCount(); got != 1 {
		t.Errorf("faultCount() = %v, want 1", got)
	}
	if !faults.isInjected(2) || faults.isInjected(1) || faults.isInjected(3) {
		t.Errorf("armed set is %v, want node 2 only", armed)
	}
	faults.clear()
}

// A request with no mode, an unknown mode, or an unknown node must be refused
// rather than treated as "clear this node". Silently clearing would disarm the
// scenario the operator is in the middle of demonstrating.
func TestAnIncompleteOrUnknownRequestIsRefused(t *testing.T) {
	node := fiveCluster()
	faultPost(t, node, "node=1&mode="+FaultTamper+"&fanout=0")

	for _, query := range []string{"node=1&fanout=0", "node=1&mode=&fanout=0",
		"node=1&mode=silent_lieutenant&fanout=0", "node=1&mode=nonsense&fanout=0",
		"node=99&mode=" + FaultTamper + "&fanout=0"} {
		code, _ := faultPost(t, node, query)
		if code != http.StatusBadRequest {
			t.Errorf("%q: status %v, want 400", query, code)
		}
	}

	// None of those refusals may have disturbed the fault that was already armed.
	if !faults.isInjected(1) || node.faultCount() != 1 {
		t.Errorf("refused requests changed the armed set: %v", faults.snapshot())
	}
	faults.clear()
}

// A fault form is only meaningful for the role that performs it. Accepting a
// forging commander would show a CA rejection that sec. IV.A does not have, since
// there every signature is genuine; accepting an equivocating lieutenant would
// show a conflict the theory does not attribute to it.
func TestEachFaultFormBelongsToItsOwnRole(t *testing.T) {
	node := fiveCluster()

	cases := []struct {
		node message.Identify
		mode string
		ok   bool
	}{
		{0, FaultEquivocate, true},
		{0, FaultTamper, false},
		{1, FaultTamper, true},
		{1, FaultEquivocate, false},
		{0, FaultNone, true},
		{1, FaultNone, true},
	}
	for _, c := range cases {
		faults.clear()
		code, _ := faultPost(t, node, "node="+strconv.Itoa(int(c.node))+"&mode="+c.mode+"&fanout=0")
		if c.ok && code != http.StatusOK {
			t.Errorf("node %v mode %v: status %v, want 200", c.node, c.mode, code)
		}
		if !c.ok && code != http.StatusBadRequest {
			t.Errorf("node %v mode %v: status %v, want 400: that role cannot perform that fault",
				c.node, c.mode, code)
		}
		if !c.ok && faults.isInjected(c.node) {
			t.Errorf("node %v armed with %v after the request was refused", c.node, c.mode)
		}
	}
	faults.clear()
}

// The commander is one of the f malicious user nodes when it equivocates, so the
// count the page shows has to include it: f is a number of faulty participants,
// not a number of faulty lieutenants.
func TestTheEquivocatingCommanderCountsAsOneOfTheFaults(t *testing.T) {
	node := fiveCluster()

	faultPost(t, node, "node=0&mode="+FaultEquivocate+"&fanout=0")

	if got := node.faultCount(); got != 1 {
		t.Errorf("faultCount() = %v, want 1: the commander is one faulty participant", got)
	}
	if !node.premiseHolds() {
		t.Errorf("at N=5, f=1 the precondition must still hold, whoever is faulty")
	}
	faults.clear()
}

// Clearing is the recovery path of the demo, so it has to be reachable through the
// same API that armed the fault.
func TestClearingAllFaultsThroughTheAPI(t *testing.T) {
	node := fiveCluster()
	faultPost(t, node, "node=1&mode="+FaultTamper+"&fanout=0")
	faultPost(t, node, "node=0&mode="+FaultEquivocate+"&fanout=0")

	code, armed := faultPost(t, node, "clear=all&fanout=0")
	if code != http.StatusOK {
		t.Fatalf("clearing: status %v, want 200", code)
	}
	if node.faultCount() != 0 || len(armed) != 0 {
		t.Errorf("after clearing, faultCount() = %v and armed = %v, want 0 and nothing",
			node.faultCount(), armed)
	}
	if !node.premiseHolds() {
		t.Errorf("a cleared cluster must satisfy the precondition")
	}
}

// The page reads one endpoint to decide which nodes it may offer, so that list has
// to exclude the CA: a dropdown that still lists it invites a request the orderer
// refuses, and a screenshot of a refusal.
func TestTheInjectableListOfferedToThePageExcludesTheCA(t *testing.T) {
	node := fiveCluster()

	recorder := httptest.NewRecorder()
	node.handleFaultList(recorder, httptest.NewRequest(http.MethodGet, "/fault/list", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %v, want 200", recorder.Code)
	}
	var payload struct {
		Injectable []message.Identify `json:"injectable"`
		CAID       message.Identify   `json:"ca_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("fault list is not JSON: %v", err)
	}

	for _, id := range payload.Injectable {
		if id == payload.CAID {
			t.Errorf("the page is offered the CA (%v) as an injectable node", id)
		}
	}
	if len(payload.Injectable) != node.participantCount() {
		t.Errorf("the page is offered %v nodes, want the %v user nodes",
			len(payload.Injectable), node.participantCount())
	}
}
