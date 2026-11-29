package node

import (
	"bytes"
	"fmt"
	"sort"
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// The collected set F is where the agreement claim of the theory actually lives.
// protocol_description.pdf sec. IV.A concludes that the three lieutenants all end
// up holding {m1,m2,m3} and therefore all reach the same decision, the default
// output; sec. IV.B concludes the same set is {m,m,m}, so all three decide m.
// Neither conclusion follows from Decide alone: it holds only if the accumulator
// a backup ends its lap with really yields one message per backup node, and if the
// lap a backup starts for itself changes nothing but the order of them.
//
// The layout below is written from the protocol step rather than from the code.
// MS L370-376 defines the packet a lap hands on as
//
//	G^i_{j->j+1} = G^i_{j-1->j} U O^j U {sigma^i_{j->j+1}},  O^j = {m_j; sigma_j}
//
// so every step appends one message and two signatures: the commander's signature
// on m_j, and the forwarder's signature on the extended packet. A message is
// MessageLength bits; a signature is the two KeyLength strings of the manuscript.

// sigLength is one QDS signature on the wire: the hash string and the factor
// string, in the order the message types carry them.
const sigLength = 2 * message.KeyLength

// lapStride is one element of F inside the accumulated packet:
// [ m_j | sigma_j | sigma^i_{j->j+1} ].
const lapStride = message.MessageLength + sigLength + sigLength

// lap builds the accumulator one backup holds when its own lap is complete, from
// the values the commander signed. It is a test-side model of the ring, so a
// change to the production slicing cannot quietly drag the expectation with it.
type lap struct{ acc []byte }

// visit is one step of the lap: gather O^j, then sign the extended packet.
func (l *lap) visit(value, commanderSig, forwarderSig []byte) {
	l.acc = append(l.acc, value...)
	l.acc = append(l.acc, commanderSig...)
	l.acc = append(l.acc, forwarderSig...)
}

// sig returns signature-shaped filler. Deliberately not a message: the bytes of a
// signature are not one bit per byte, so if any of them leaked into F the shape
// assertion below notices.
func sig(seed byte) []byte {
	out := make([]byte, sigLength)
	for i := range out {
		out[i] = seed + byte(i)
	}
	return out
}

// tagsOf renders a collected set as the short tags the demo page colours by, so a
// test can name a set instead of comparing megabytes of digest.
func tagsOf(set [][]byte) []string {
	node := &Node{}
	out := make([]string, 0, len(set))
	for _, value := range set {
		out = append(out, node.tagOf(value))
	}
	return out
}

// sortedSet is the set as the theory states it: {m1,m2,m3} carries no order, so
// the order one lap happened to collect the elements in is not part of a claim.
func sortedSet(tags []string) string {
	out := append([]string{}, tags...)
	sort.Strings(out)
	return fmt.Sprint(out)
}

// The four values the commander signs in the demonstrated cluster (N = 5, so F
// has one element per backup node). Distinct, which is what makes sec. IV.A
// decide the default output.
var fourValues = [][]byte{messageValue(11), messageValue(22), messageValue(33), messageValue(44)}

// One completed lap must hand D exactly the messages the commander signed, and
// none of the signatures travelling with them.
func TestCollectedSetIsOneMessagePerBackup(t *testing.T) {
	node := fiveCluster()

	round := &lap{}
	for i, value := range fourValues {
		round.visit(value, sig(byte(0x40+i)), sig(byte(0x80+i)))
	}

	got := node.CollectF(round.acc)

	if len(got) != len(fourValues) {
		t.Fatalf("F holds %v elements, want %v: one per backup node (MS L378)", len(got), len(fourValues))
	}
	for i := range fourValues {
		assertMessageShape(t, fmt.Sprintf("element %v of F", i), got[i])
		if !bytes.Equal(got[i], fourValues[i]) {
			t.Errorf("element %v of F is not the message signed for that backup: tag %v, want %v",
				i, node.tagOf(got[i]), node.tagOf(fourValues[i]))
		}
	}
}

// Sec. IV.A: every honest lieutenant ends up with the same messages, so every
// honest lieutenant makes the same decision. Each backup starts its own lap, so
// the same elements reach the backups in different orders; what must not change is
// the set, and with it the output of D. Without this, the demo's headline result,
// one agreed default output while the CA rejected nothing, would be an artefact of
// the order one particular lap collected the values in.
func TestEveryLapYieldsTheSameSetAndSoTheSameDecision(t *testing.T) {
	node := fiveCluster()

	var firstSet string
	var decided []byte
	for shift := range fourValues {
		round := &lap{}
		for k := range fourValues {
			j := (k + shift) % len(fourValues)
			round.visit(fourValues[j], sig(byte(0x40+j)), sig(byte(0x80+j)))
		}

		got := node.CollectF(round.acc)
		if len(got) != len(fourValues) {
			t.Fatalf("the lap starting at backup %v collected %v elements, want %v",
				shift+1, len(got), len(fourValues))
		}
		set := sortedSet(tagsOf(got))
		if firstSet == "" {
			firstSet, decided = set, node.Decide(got)
			continue
		}
		if set != firstSet {
			t.Errorf("the lap starting at backup %v holds %v, want the same set as the others: %v",
				shift+1, set, firstSet)
		}
		if !bytes.Equal(node.Decide(got), decided) {
			t.Errorf("the lap starting at backup %v decided differently from the others", shift+1)
		}
	}

	// The values are distinct, so the agreement is on the default output. A nil
	// here would mean the honest backups agreed on a value that no commander
	// broadcast to all of them, which is the safety violation the section rules out.
	if decided != nil {
		t.Errorf("the honest backups agreed on a value; sec. IV.A has all of them decide the default output")
	}
}

// FIG.21: the forged packet substitutes m* for one message only, and the CA
// answers that the signature over it is invalid. For the demo to show that a
// forged value cannot change a decision, the other elements have to survive
// untouched, which is only true when they are read at the stride the ring writes.
func TestAForgedElementReplacesOnlyItsOwnMessage(t *testing.T) {
	node := fiveCluster()
	forged := messageValue(55)
	const tamperedBy = 2 // the third element, the one R_3 forges in FIG.21

	clean, cheated := &lap{}, &lap{}
	for i, value := range fourValues {
		clean.visit(value, sig(byte(0x40+i)), sig(byte(0x80+i)))
		if i == tamperedBy {
			value = forged
		}
		cheated.visit(value, sig(byte(0x40+i)), sig(byte(0x80+i)))
	}

	before, after := tagsOf(node.CollectF(clean.acc)), tagsOf(node.CollectF(cheated.acc))

	if len(before) != len(after) || len(after) != len(fourValues) {
		t.Fatalf("F sizes %v and %v, want %v", len(before), len(after), len(fourValues))
	}
	if before[tamperedBy] == after[tamperedBy] {
		t.Errorf("the forged message is not visible in F, so the decision could not be affected by it")
	}
	if want := node.tagOf(forged); after[tamperedBy] != want {
		t.Errorf("element %v is %v, want the forged value %v", tamperedBy, after[tamperedBy], want)
	}
	for i := range before {
		if i != tamperedBy && before[i] != after[i] {
			t.Errorf("element %v went from %v to %v: FIG.21 forges one message, so the others must survive",
				i, before[i], after[i])
		}
	}
}

// An interrupted lap is not an input to a decision. The accumulator is then short,
// and reading a full set out of it would invent elements the ring never gathered.
func TestAShortLapYieldsOnlyTheElementsItHolds(t *testing.T) {
	node := fiveCluster()

	round := &lap{}
	round.visit(fourValues[0], sig(0x40), sig(0x80))
	round.visit(fourValues[1], sig(0x41), sig(0x81))
	round.acc = append(round.acc, fourValues[2][:message.MessageLength/2]...) // cut off mid-message

	if got := node.CollectF(round.acc); len(got) != 2 {
		t.Errorf("F holds %v elements from %v bytes, want the 2 whole messages: a partial element is not a value",
			len(got), len(round.acc))
	}
}

// Reading a short accumulator honestly is only half of it: a short set must also
// never become a decision. MS L378 defines the input of D as F^i = {m_1..m_{N-1}},
// one element per lieutenant, so a set with fewer elements is not that input. The
// hazard is not academic: a single-element set is trivially unanimous, so a node that
// decided on one element would write a block it never gathered agreement for, while
// the nodes holding the complete set decide something else.
func TestAShortSetNeverBecomesADecision(t *testing.T) {
	node := fiveCluster()
	node.id = 1
	openRound(node)

	value, err := message.Digest(node.QBAMainMessage[0].Message)
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	node.QBAMainMessage[0].Digest = value

	// One element only: an interrupted lap. The element equals this node's own
	// batch, so a naive unanimity test would pass and the node would write.
	short := &lap{}
	short.visit(value, sig(0x40), sig(0x80))
	if got := node.CollectF(short.acc); len(got) != 1 {
		t.Fatalf("fixture built %v elements, want 1", len(got))
	}
	node.QBAMessageBackup = []message.QBAForwardMessage{{Digest: short.acc}}

	node.handleExecute(&message.QBACommitMessage{ID: node.GetCAID(), SenderID: node.GetCAID()})

	if written := len(node.buffer.BatchExecute()); written > 0 {
		t.Errorf("a lieutenant decided and queued %v block(s) on a 1-element set, want none: F is {m_1..m_(N-1)}",
			written)
	}
}
