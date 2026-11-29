package node

import (
	"bytes"
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// These are the two adversarial behaviours the demo shows, so they are pinned
// against what the theory says each one does:
//
//   * protocol_description.pdf sec. IV.A: an unfaithful master signs a *different*
//     message for each lieutenant, and each signature stays valid, so the CA
//     rejects nothing and the honest lieutenants end up holding the same set.
//   * sec. IV.B and FIG.21: a forging lieutenant alters the message it forwards,
//     and the CA rejects the signature over it.

// The backups of the demonstrated cluster, in the order the ring visits them.
var backups = []message.Identify{1, 2, 3, 4}

// An equivocating master hands every lieutenant a different value, which is what
// makes the collected set conflicting for everybody (sec. IV.A).
func TestEquivocationGivesEveryLieutenantADifferentValue(t *testing.T) {
	node := fiveCluster()
	faults.set(0, FaultEquivocate)

	base := messageValue(0x96)
	seen := map[string]message.Identify{}
	for _, recipient := range backups {
		signed := node.equivocatedDigest(base, recipient)
		if bytes.Equal(signed, base) {
			t.Errorf("recipient %v received the untouched message: an equivocating master must deviate", recipient)
		}
		tag := string(signed)
		if other, clash := seen[tag]; clash {
			t.Errorf("recipients %v and %v received the same value, so their sets would not conflict", other, recipient)
		}
		seen[tag] = recipient
	}
	faults.clear()
}

// The deviation stays inside the message format, because the master's signatures
// are all genuine in sec. IV.A. A value the QDS could not sign would make the CA
// reject a signature, and that belongs to the forging lieutenant of sec. IV.B.
func TestEquivocationStaysAWellFormedMessage(t *testing.T) {
	node := fiveCluster()
	faults.set(0, FaultEquivocate)

	base := messageValue(0x69)
	for _, recipient := range backups {
		assertMessageShape(t, "equivocated value", node.equivocatedDigest(base, recipient))
	}
	faults.clear()
}

// An honest master signs the same message for everybody: sec. IV.B has the honest
// master S sign one message m for all three lieutenants.
func TestHonestMasterSignsOneValueForAll(t *testing.T) {
	node := fiveCluster()

	base := messageValue(0x5a)
	for _, recipient := range backups {
		if got := node.equivocatedDigest(base, recipient); !bytes.Equal(got, base) {
			t.Errorf("honest master changed the message for recipient %v", recipient)
		}
	}
}

// A forging lieutenant alters the segment it is forwarding, and only that
// segment, so the earlier signatures in the packet are still the ones the CA
// recorded and check as unchanged (FIG.21 rule (b)).
func TestForgeryAltersOnlyTheSegmentBeingForwarded(t *testing.T) {
	node := fiveCluster()

	// Two segments already gathered, the newest one about to be forwarded.
	acc := append(append([]byte{}, messageValue(0x3c)...), messageValue(0xc3)...)
	forged := node.tamperedDigest(acc)

	stride := message.MessageLength
	if bytes.Equal(forged[stride:], acc[stride:]) {
		t.Errorf("the forwarded segment was not altered, so the CA would have nothing to reject")
	}
	if !bytes.Equal(forged[:stride], acc[:stride]) {
		t.Errorf("an earlier segment was altered: FIG.21 forges only the newest one")
	}
	// The forged value is still a message: what the CA declares invalid is the
	// signature over it, not its format.
	assertMessageShape(t, "forged segment", forged[stride:])
}
