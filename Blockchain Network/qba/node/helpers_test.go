package node

import (
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus"
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// Shared fixtures for the qba tests.

// messageValue builds a message of the canonical length from a seed, so a test
// can name a value without spelling out 4096 bytes.
//
// The protocol stores one bit per byte, so every byte is 0 or 1: that is what the
// demo shows as well, where the master's values read 01010101 or 00010001. Byte i
// carries bit i mod 8 of the seed, which makes the mapping seed to message
// injective, so distinct seeds really are distinct values.
func messageValue(seed byte) []byte {
	v := make([]byte, message.MessageLength)
	for i := range v {
		v[i] = (seed >> uint(i%8)) & 1
	}
	return v
}

// assertMessageShape fails when a value left the message format. A value that is
// not a legal message would be rejected for the wrong reason: the theory has the
// CA reject a *signature* (FIG.21), never a malformed message.
func assertMessageShape(t *testing.T, who string, v []byte) {
	t.Helper()
	if len(v) != message.MessageLength {
		t.Fatalf("%v: length %v, want %v", who, len(v), message.MessageLength)
	}
	for i, b := range v {
		if b != 0 && b != 1 {
			t.Fatalf("%v: byte %v is %v, the message is a sequence of bits", who, i, b)
		}
	}
}

// rotate is what the circular collection phase does to the set: every lieutenant
// starts its own lap, so the same elements reach it in a different order.
func rotate(set [][]byte, by int) [][]byte {
	out := make([][]byte, len(set))
	for i := range set {
		out[i] = set[(i+by)%len(set)]
	}
	return out
}

// newCluster is a cluster of userNodes user nodes plus the CA as the last table
// entry. The CA never takes part in the count and is never injected. The injected
// nodes are backups, so injecting f never touches the master.
func newCluster(userNodes int, injected int) *Node {
	table := make(map[message.Identify]string, userNodes+1)
	for i := 0; i <= userNodes; i++ {
		table[message.Identify(i)] = "127.0.0.1"
	}
	faults.clear()
	for i := 1; i <= injected; i++ {
		faults.set(message.Identify(i), FaultTamper)
	}
	// executeNotify is the hand-off to the block writing thread. The real orderer
	// runs that thread; a test only needs somewhere for the send to land, and a
	// nil channel would block the test forever.
	return &Node{
		id: 0, table: table, buffer: message.NewBuffer(),
		executeNotify: make(chan bool, 4),
		supports:      make(map[string]consensus.ConsenterSupport),
	}
}

// fiveCluster is the configuration the paper demonstrates: N = 5, f_max = 3.
func fiveCluster() *Node { return newCluster(5, 0) }

// signedRound models what a commander holds once it has signed a round: a batch and
// the digest of that batch, paired the way message.NewQBAMessage pairs them.
//
// A fixture that invents a digest instead of computing one models a round no honest
// commander could produce, and tests written on it can pass for the wrong reason:
// the digest is the value the signatures cover, so binding a write to it only means
// something when the two genuinely come from the same batch.
func signedRound() message.QBAMessage {
	batch := message.Message{Requests: []*message.Request{
		{ID: message.Identify(1), TimeStamp: message.TimeStamp(7)},
		{ID: message.Identify(2), TimeStamp: message.TimeStamp(9)},
	}}
	digest, err := message.Digest(batch)
	if err != nil {
		// Digest only fails when JSON encoding fails, which this type cannot do. A
		// fixture that could not build its own input would silently test nothing, so
		// it stops here rather than handing back a half-made round.
		panic("the fixture cannot digest its own batch: " + err.Error())
	}
	return message.QBAMessage{Digest: digest, Message: batch}
}

// roundCounters is the observable life-time counters of the round manager, taken
// before and after an action so a test can assert the action cost nothing rather
// than assert an absolute number inherited from an earlier test.
type roundCounters struct {
	attempt, restarts, dropped int
}

func counters() roundCounters {
	attempt, restarts, dropped, _, _, _ := round.snapshot()
	return roundCounters{attempt, restarts, dropped}
}
