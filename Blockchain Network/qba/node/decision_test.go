package node

import (
	"bytes"
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// The decision function D is what carries the paper's consistency claim, so
// these expectations come from the protocol statement rather than from the code:
// QBC_JSAC.tex L378 says D is deterministic and "identical inputs will result in
// the same output for all honest nodes", and protocol_description.pdf sec. IV.A
// works out an equivocating master where all three lieutenants end up with the
// same set {m1, m2, m3} and therefore the same decision.

// Honest lieutenants hold the same elements in different orders and must still
// decide the same thing, otherwise the consistency condition is not met.
func TestDecisionIgnoresTheOrderTheRingCollectedIn(t *testing.T) {
	node := &Node{}

	unanimous := [][]byte{messageValue(7), messageValue(7), messageValue(7), messageValue(7)}
	conflicting := [][]byte{messageValue(7), messageValue(8), messageValue(9), messageValue(7)}

	cases := []struct {
		name string
		set  [][]byte
		want []byte
	}{
		{"every element equal decides that element", unanimous, messageValue(7)},
		{"a conflicting set decides the default output", conflicting, nil},
		{"one element differing decides the default output",
			[][]byte{messageValue(7), messageValue(7), messageValue(7), messageValue(8)}, nil},
		{"an empty set decides the default output", [][]byte{}, nil},
	}

	for _, c := range cases {
		rotations := len(c.set)
		if rotations == 0 {
			rotations = 1 // an empty set has no rotation, but it still decides
		}
		for by := 0; by < rotations; by++ {
			got := node.Decide(rotate(c.set, by))
			if c.want == nil {
				if got != nil {
					t.Errorf("%v: rotation %v returned a value, want the default output", c.name, by)
				}
				continue
			}
			if got == nil || !bytes.Equal(got, c.want) {
				t.Errorf("%v: rotation %v returned a different decision", c.name, by)
			}
		}
	}
}

// A decision must never depend on which node evaluates it: D reads the set it is
// handed and nothing else.
func TestDecisionDependsOnTheSetAlone(t *testing.T) {
	set := [][]byte{messageValue(3), messageValue(3), messageValue(3)}
	other := fiveCluster()
	other.id = 3

	if a, b := (&Node{}).Decide(set), other.Decide(set); !bytes.Equal(a, b) {
		t.Errorf("two nodes given the same set decided differently")
	}
}

// The receipts the master tallies are the answers of the backups. The protocol
// demands an answer from every node, so a Byzantine backup does answer; its
// answer is simply not evidence that the honest participants agreed
// (protocol_description.pdf sec. I.A constrains only the honest lieutenants).
func TestOnlyHonestReceiptsCountAsAgreement(t *testing.T) {
	node := fiveCluster()
	faults.set(2, FaultTamper)

	// Every backup answers, as required.
	for _, id := range []message.Identify{1, 2, 3, 4} {
		node.buffer.BufferQBACommitMsg(&message.QBACommitMessage{
			ID:         id,
			SenderID:   id,
			CommitType: CommitDecisionDefault,
		})
	}

	if got := node.HonestReceiptCount(CommitDecisionDefault); got != 3 {
		t.Errorf("HonestReceiptCount() = %v, want 3: node 2 is injected, its answer is not evidence", got)
	}
	if got := node.honestBackupCount(); got != 3 {
		t.Errorf("honestBackupCount() = %v, want 3 of the 4 backups", got)
	}
	// The injected node still answered: counting evidence must not be confused
	// with withholding a reply.
	if got := len(node.buffer.CommitSenders(CommitDecisionDefault)); got != 4 {
		t.Errorf("CommitSenders() = %v, want 4: every backup replies, honest or not", got)
	}
}

// Receipts of one kind must not be counted as the other: the default output is
// not an order, and the tally that writes a block only reads order receipts.
func TestReceiptsOfDifferentKindsDoNotMix(t *testing.T) {
	node := fiveCluster()
	node.buffer.BufferQBACommitMsg(&message.QBACommitMessage{ID: 1, CommitType: CommitDecisionDefault})
	node.buffer.BufferQBACommitMsg(&message.QBACommitMessage{ID: 2, CommitType: "all signature valid"})

	if got := node.HonestReceiptCount(CommitDecisionDefault); got != 1 {
		t.Errorf("default receipts counted = %v, want 1", got)
	}
	if got := node.buffer.CountConfirmedBackups(); got != 1 {
		t.Errorf("order receipts counted = %v, want 1", got)
	}
}
