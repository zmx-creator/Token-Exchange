package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// Arming a fault through one orderer is documented, in admin.go and in the design
// notes, as arming the cluster. That is not cosmetic: every process computes its own
// honestBackupCount from its own registry, and that count is the threshold the master
// and the CA use to decide when a round has been decided. Two processes that disagree
// about which nodes are faulty therefore disagree about when to write a block, and a
// demonstration of f = 3 can silently run with a different f on different nodes.
//
// The relay was fire and forget: a goroutine per peer, no retry, and an answer of
// {"ok":true} whatever happened. On a virtual machine running six orderers, a lost
// relay was observed in practice, with the registries ending up as 3, 1, 1, 3, 2 and 3
// injected nodes. The endpoint has to know whether the cluster took the instruction,
// and say so when it did not.

// peer is one orderer in a test cluster: it records the relayed fault requests and
// can be made to refuse them, which is how a lost relay is simulated.
type peer struct {
	lock    sync.Mutex
	handled []string
	refuse  bool
	server  *httptest.Server
}

func newPeer(t *testing.T, refuse bool) *peer {
	t.Helper()
	p := &peer{refuse: refuse}
	p.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.lock.Lock()
		defer p.lock.Unlock()
		if p.refuse {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		p.handled = append(p.handled, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true,"faults":{}}`))
	}))
	t.Cleanup(p.server.Close)
	return p
}

func (p *peer) seen() []string {
	p.lock.Lock()
	defer p.lock.Unlock()
	return append([]string{}, p.handled...)
}

// clusterOf wires a master node to numPeers recording peers, all of which behave, and
// returns the node to post to.
func clusterOf(t *testing.T, numPeers int, refuse ...int) (*Node, []*peer) {
	t.Helper()
	faults.clear()
	peers := make([]*peer, numPeers)
	table := make(map[message.Identify]string, numPeers+1)
	for i := range peers {
		bad := false
		for _, index := range refuse {
			if index == i {
				bad = true
			}
		}
		peers[i] = newPeer(t, bad)
		table[message.Identify(i+1)] = peers[i].server.URL
	}
	// The CA occupies the last table entry, as everywhere else in these tests.
	table[message.Identify(numPeers+1)] = "http://127.0.0.1:1"
	return &Node{id: 0, table: table, buffer: message.NewBuffer(), executeNotify: make(chan bool, 4)}, peers
}

func faultJSON(t *testing.T, node *Node, query string) map[string]interface{} {
	t.Helper()
	recorder := httptest.NewRecorder()
	node.handleFault(recorder, httptest.NewRequest(http.MethodPost, "/fault?"+query, nil))
	var payload map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("answer is not JSON (%v): %v", err, recorder.Body)
	}
	payload["__status"] = recorder.Code
	return payload
}

// The documented contract: one request arms every process.
func TestArmingOneOrdererReachesEveryProcess(t *testing.T) {
	node, peers := clusterOf(t, 5)

	code := faultJSON(t, node, "node=3&mode="+FaultTamper)["__status"]
	if code != http.StatusOK {
		t.Fatalf("status %v, want 200", code)
	}

	wanted := "node=3&mode=" + FaultTamper + "&fanout=0"
	for i, p := range peers {
		found := false
		for _, query := range p.seen() {
			if query == wanted {
				found = true
			}
		}
		if !found {
			t.Errorf("peer %v was never told about the fault: it will count honest backups differently", i+1)
		}
	}
	faults.clear()
}

// A peer that does not take the instruction must be reported, not swallowed. The
// answer must not read as a success, because the caller cannot otherwise tell whether
// the cluster holds the fault set it is about to demonstrate.
func TestAnOrdererThatDoesNotTakeTheFaultIsReported(t *testing.T) {
	node, _ := clusterOf(t, 3, 1) // the second peer refuses everything

	payload := faultJSON(t, node, "node=2&mode="+FaultTamper)

	if payload["ok"] == true {
		t.Errorf("the endpoint reported success although a process refused: %v", payload)
	}
	failures, _ := payload["failed"].(string)
	if failures == "" {
		t.Errorf("the answer names no failed node, so the operator cannot tell what to redo: %v", payload)
	}
	faults.clear()
}

// Clearing is the recovery path, and a clear that reaches only part of the cluster is
// worse than no clear: the demo would read as honest while some process still holds a
// fault armed. The same reporting therefore applies.
func TestClearingIsReportedTheSameWay(t *testing.T) {
	node, _ := clusterOf(t, 3, 2)

	payload := faultJSON(t, node, "clear=all")

	if payload["ok"] == true {
		t.Errorf("clearing reported success although a process refused: %v", payload)
	}
	faults.clear()
}

// A relay that fails once and succeeds on a retry is the ordinary case on a busy
// virtual machine, and it must not be surfaced as a failure: the demonstration would
// otherwise be blocked by a hiccup that the code already recovered from.
func TestARelayIsRetriedBeforeItIsCalledAFailure(t *testing.T) {
	faults.clear()

	var calls int
	lock := sync.Mutex{}
	flap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		calls++
		attempt := calls
		lock.Unlock()
		if attempt == 1 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`{"ok":true,"faults":{}}`))
	}))
	defer flap.Close()

	good := newPeer(t, false)
	node := &Node{
		id:    0,
		table: map[message.Identify]string{1: flap.URL, 2: good.server.URL, 3: "http://127.0.0.1:1"},
	}

	payload := faultJSON(t, node, "node=2&mode="+FaultTamper)

	if payload["ok"] != true {
		t.Errorf("a relay that recovered on retry was reported as a failure: %v", payload)
	}
	if calls < 2 {
		t.Errorf("the refusing peer was contacted %v time(s), want at least 2: nothing retried", calls)
	}
	faults.clear()
}
