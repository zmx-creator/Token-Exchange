package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// What a lieutenant sends is as much a part of the protocol as what it writes, and
// it is the part the master acts on: the commander writes a block because the honest
// lieutenants answered that they agreed. A node that will not write a block must
// therefore not first send that answer, or the commander gets the unanimity it needs
// while one ledger moves and another does not.
//
// The answers are sent over HTTP, so an assertion on this node's own buffers proves
// nothing: an earlier version of this test looked in the local buffer, found nothing,
// and passed while the announcement was in fact being made. What has to be observed
// is what the commander receives, so the node table points at a server that records
// it.

// recorder is a stand-in for the rest of the cluster: it accepts the protocol
// endpoints and keeps a count of every commit message by kind.
type recorder struct {
	lock   sync.Mutex
	commits map[string]int
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/qbacommit" {
		return
	}
	var msg message.QBACommitMessage
	if err := json.NewDecoder(req.Body).Decode(&msg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	r.lock.Lock()
	defer r.lock.Unlock()
	if r.commits == nil {
		r.commits = map[string]int{}
	}
	r.commits[msg.CommitType]++
}

func (r *recorder) count(commit string) int {
	r.lock.Lock()
	defer r.lock.Unlock()
	return r.commits[commit]
}

// clusterNetwork gives a node a commander and a CA that actually receive what it
// sends. Everything else keeps the addresses the fixture uses, which no test drives.
func clusterNetwork(t *testing.T, node *Node) *recorder {
	t.Helper()
	rec := &recorder{}
	server := httptest.NewServer(rec)
	t.Cleanup(server.Close)

	node.table[node.GetPrimary()] = server.URL
	node.table[node.GetCAID()] = server.URL
	return rec
}

// gatheredOf builds the accumulated packet one lieutenant holds at the end of a
// complete lap, with the same value repeated so D returns it.
func gatheredOf(value []byte) []message.QBAForwardMessage {
	stride := message.MessageLength + 4*message.KeyLength
	acc := make([]byte, 0, 4*stride)
	for i := 0; i < 4; i++ {
		acc = append(acc, value...)
		acc = append(acc, make([]byte, 4*message.KeyLength)...)
	}
	return []message.QBAForwardMessage{{Digest: acc}}
}

// An honest round is announced, and the block follows: the answer is what makes the
// commander write, so a check that suppressed it would stop the demo.
func TestALieutenantAnnouncesAnOrderItCanExecute(t *testing.T) {
	node := fiveCluster()
	node.id = 1
	openRound(node)
	sent := clusterNetwork(t, node)

	value, err := message.Digest(node.QBAMainMessage[0].Message)
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	node.QBAMainMessage[0].Digest = value
	node.QBAMessageBackup = gatheredOf(value)

	node.handleExecute(&message.QBACommitMessage{ID: node.GetCAID(), SenderID: node.GetCAID()})

	// The sends are asynchronous, so the honest case is the control for the test
	// below: if this did not arrive, the recorder would be blind and a zero count
	// elsewhere would prove nothing.
	if !waitFor(func() bool { return sent.count("all signature valid") >= 1 }) {
		t.Fatalf("the honest lieutenant's agreement never reached the commander, so the recorder cannot observe sends")
	}
	if got := len(node.buffer.BatchExecute()); got != 1 {
		t.Errorf("an honest round queued %v batches, want 1", got)
	}
}

// The commander signs one digest and hands this lieutenant a different payload. The
// node must neither write nor announce agreement, and the second half is the one that
// matters: an announcement without a write leaves the commander holding the unanimity
// of an honest round and produces exactly the divergence the protocol rules out.
func TestALieutenantRefusesToAnnounceAnOrderItCannotExecute(t *testing.T) {
	node := fiveCluster()
	node.id = 1
	openRound(node)
	sent := clusterNetwork(t, node)

	signed, err := message.Digest(boundBatch(1, 2))
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	node.QBAMainMessage = []message.QBAMessage{{Digest: signed, Message: boundBatch(9, 9)}}
	node.QBAMessageBackup = gatheredOf(signed)

	node.handleExecute(&message.QBACommitMessage{ID: node.GetCAID(), SenderID: node.GetCAID()})

	if got := len(node.buffer.BatchExecute()); got != 0 {
		t.Errorf("queued %v batches for a payload that does not match the signed digest, want 0", got)
	}
	// Silence is asserted after the same window the honest case needed to deliver,
	// and the test above proves that window is enough for this recorder to see a send.
	time.Sleep(200 * time.Millisecond)
	if got := sent.count("all signature valid"); got != 0 {
		t.Errorf("the lieutenant sent %v agreement answers it will not honour, want 0: the commander writes on these", got)
	}
}

// waitFor polls until settled reports true, and reports whether it ever did. A
// helper that returned nothing would let a timeout look like success, which is how a
// missing message becomes an invisible pass.
func waitFor(settled func() bool) bool {
	for i := 0; i < 200; i++ {
		if settled() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}
