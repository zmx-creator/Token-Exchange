package node

import (
	"bytes"
	"log"
	"strings"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// segmentStride is the byte layout of one collected element inside the
// accumulator built during the circular collection phase:
// [message | signer sig-digest | signer sig-factor | forwarder sig-digest | forwarder sig-factor]
func segmentStride() int {
	return message.MessageLength + 4*message.KeyLength
}

// Decide is the deterministic decision function D of the semi-centralised
// circular QBA protocol (protocol_description.pdf sec. IV; manuscript L378/L382).
//
// Input : F, the message list gathered during the circular collection phase.
//         Honest backup nodes do not necessarily hold an identical F: when the
//         master equivocates, every node receives a distinct value from it, so
//         the lists differ in exactly that element (FIG.3, where R1 records m1
//         while R2 records m2). What matters is that the remaining elements are
//         shared, so a conflict seen by one honest node is seen by all of them.
// Output: the unique value when every element of F is equal, otherwise the
//         deterministic default output (nil, rendered as delta/Δ by the demo).
//
// D is a pure function of F and ignores the order of the elements, so
// "identical inputs result in the same output for all honest nodes" holds by
// construction, and a master that equivocates drives every honest node to the
// same output delta.
func (n *Node) Decide(F [][]byte) []byte {
	if len(F) == 0 {
		return nil
	}
	for i := range F {
		if len(F[i]) == 0 || !bytes.Equal(F[i], F[0]) {
			return nil
		}
	}
	return F[0]
}

// CollectF extracts the (len(table)-2) collected message segments from the
// accumulator digest produced by the circular collection phase.
// It returns as many whole segments as the accumulator actually contains.
func (n *Node) CollectF(acc []byte) [][]byte {
	stride := segmentStride()
	count := len(n.table) - 2
	F := make([][]byte, 0, count)
	for i := 0; i < count; i++ {
		start := i * stride
		end := start + message.MessageLength
		if end > len(acc) {
			break
		}
		F = append(F, acc[start:end])
	}
	return F
}

// expectedSegments is the number of elements F must contain before D may be
// evaluated, i.e. one element per backup node.
func (n *Node) expectedSegments() int {
	return len(n.table) - 2
}

// joinTags renders a message set for the log and the demo page, e.g. "a,a,a,b".
func joinTags(tags []string) string {
	return strings.Join(tags, ",")
}

// CommitDecisionDefault is the decision receipt a backup sends when D returned
// the default output instead of an order (protocol_description.pdf sec. IV.A).
// It deliberately is not the "all signature valid" string: message/buffer.go
// counts that one to decide when a block is written, and the default output
// means there is nothing to execute.
const CommitDecisionDefault = "decision default"

// batchHash recomputes, from the batch this process holds, the value the round
// signed. It returns nil when no round message is held.
//
// This is not an added protocol step. The digest is defined as the value the QDS
// signature covers, so a receiver can always recompute it from the payload in hand
// and ask whether the two agree. Without that question, D decides a *digest* while
// the ledger is made of a *payload*, and nothing ties them together: a commander
// could sign one digest and hand each lieutenant a different payload, every honest
// lieutenant would decide the same m, and each would write what it was given
// privately. Agreement would hold and the ledgers would still fork.
//
// Recomputing is safe to compare: message.Digest is defined over the JSON encoding
// of the batch, and TestDigestSurvivesTheWireEncoding shows a batch keeps its digest
// across one wire encoding, which is what makes a local recomputation comparable to
// the digest the sender computed.
func (n *Node) batchHash() []byte {
	if len(n.QBAMainMessage) < 1 {
		return nil
	}
	value, err := message.Digest(n.QBAMainMessage[0].Message)
	if err != nil {
		log.Printf("[Decision Phase][cur_node:%v]cannot recompute the digest of the held batch: %v", n.id, err)
		return nil
	}
	return value
}

// heldBatchMatchesSignedValue reports whether the batch this process would write is
// the value carried under the signature of the round. A nil on either side counts as
// a mismatch: no round message, or a batch that could not be digested, is not
// evidence that the two agree.
//
// Where this bites is the receiver. NewQBAMessage builds the digest and the message
// from the same batch, so on the commander the two agree by construction and the
// check never fires; what it guards is the backup, which stores the digest and the
// payload exactly as they arrived. A commander that signs one digest and hands each
// lieutenant a different payload then fails here, on every honest lieutenant, rather
// than forking the ledger behind four identical verdicts.
func (n *Node) heldBatchMatchesSignedValue() bool {
	if len(n.QBAMainMessage) < 1 {
		return false
	}
	recomputed := n.batchHash()
	if len(recomputed) == 0 {
		return false
	}
	return bytes.Equal(recomputed, n.QBAMainMessage[0].Digest)
}

// participantCount is N of the manuscript: the master plus the backups. The CA
// verifies every QDS but is not one of the N (QBC_JSAC.tex L382).
func (n *Node) participantCount() int { return len(n.table) - 1 }

// faultCount is f, the number of nodes the operator injected. The demo knows
// this out of band, from its own fault registry; the protocol never asks a node
// how many of its peers are Byzantine.
func (n *Node) faultCount() int {
	f := 0
	for id := range faults.snapshot() {
		if n.IsBackup(id) || id == n.GetPrimary() {
			f++
		}
	}
	return f
}

// premiseHolds reports the precondition the fault-tolerance statement is derived
// under: the mechanism "requires only two honest participants (excluding the
// CA)", N > f + 1 (QBC_JSAC.tex L382), so f_max = N - 2. The bound constrains
// the number of faults, not the roles that carry them.
func (n *Node) premiseHolds() bool {
	return n.participantCount()-n.faultCount() >= 2
}

// fMax is the largest number of faulty user nodes the mechanism still claims to
// tolerate. N > f + 1 (QBC_JSAC.tex L382) gives f_max = N - 2. It is the same
// rule premiseHolds applies, so the page cannot show a bound the cluster does
// not enforce.
func (n *Node) fMax() int {
	return n.participantCount() - 2
}

// honestBackupCount is the number of backup nodes the operator did not inject.
//
// This is a demo fixture, not a protocol mechanism: the protocol never asks a
// node which peers are Byzantine, and the consistency condition of
// protocol_description.pdf sec. I.A constrains only the *honest* lieutenants. The
// demo owns the fault registry, so it can report agreement among the honest
// participants instead of crediting a Byzantine reply with a consensus the honest
// nodes did not reach. Every node, honest or not, still sends its answer: the
// protocol requires a reply from all of them.
func (n *Node) honestBackupCount() int {
	honest := 0
	for id := range n.table {
		if n.IsBackup(id) && !faults.isInjected(id) {
			honest++
		}
	}
	return honest
}

// HonestReceiptCount counts decision receipts of one kind that came from a
// backup node which was not injected. Every backup still answers, as the
// protocol demands; the count only decides what the master and the CA accept as
// evidence that the honest participants agreed.
func (n *Node) HonestReceiptCount(commit string) int {
	count := 0
	for _, id := range n.buffer.CommitSenders(commit) {
		if n.IsBackup(id) && !faults.isInjected(id) {
			count++
		}
	}
	return count
}
