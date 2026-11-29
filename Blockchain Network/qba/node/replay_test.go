package node

import (
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// A lieutenant that will not write a block must not first announce that it would.
//
// The two statements have to agree, because the master writes on the strength of the
// announcements: a node that answers "all signature valid" and then refuses to write
// leaves the master with the unanimity it needs and the lieutenant with no block, so
// the commander's ledger and the lieutenants' ledgers diverge. That is a fork, and it
// is the outcome the binding check exists to prevent, so the check has to run before
// the announcement rather than after it.
func TestALieutenantThatRefusesToWriteNeverAnnouncesAgreement(t *testing.T) {
	node := fiveCluster()
	node.id = 1
	openRound(node)

	// The round signed one digest; this node was handed a different payload under
	// it, which is what an unfaithful commander would do.
	signed, err := message.Digest(boundBatch(1, 2))
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	node.QBAMainMessage = []message.QBAMessage{{Digest: signed, Message: boundBatch(9, 9)}}

	stride := message.MessageLength + 4*message.KeyLength
	accumulator := make([]byte, 0, 4*stride)
	for i := 0; i < 4; i++ {
		accumulator = append(accumulator, signed...)
		accumulator = append(accumulator, make([]byte, 4*message.KeyLength)...)
	}
	node.QBAMessageBackup = []message.QBAForwardMessage{{Digest: accumulator}}

	node.handleExecute(&message.QBACommitMessage{ID: node.GetCAID(), SenderID: node.GetCAID()})

	if written := len(node.buffer.BatchExecute()); written != 0 {
		t.Errorf("queued %v blocks for a payload that does not match the signed digest, want 0", written)
	}

	// The point of the check: having refused, it must not have told the master that
	// it agreed. An "all signature valid" announcement here is what forks the ledger.
	for _, id := range node.buffer.CommitSenders("all signature valid") {
		if id == node.id {
			t.Errorf("lieutenant %v announced agreement while refusing to write: the master would write on that answer", id)
		}
	}
}

// The same round must not be decided twice. After the block has been queued the
// round is over, so a second set of receipts -- a duplicate delivery, or a replay --
// must find nothing left to decide. Before this was checked, replaying the four
// receipts queued the batch a second time and wrote a second block.
func TestARoundCannotBeDecidedTwice(t *testing.T) {
	node := fiveCluster()
	openRound(node)

	receipts := func() {
		for _, id := range []message.Identify{1, 2, 3, 4} {
			node.handleDecisionReceipt(&message.QBACommitMessage{
				ID: id, SenderID: id, CommitType: "all signature valid",
				Digest: node.QBAMainMessage[0].Digest,
			})
		}
	}

	receipts()
	first := len(node.buffer.BatchExecute())
	if first != 1 {
		t.Fatalf("the first set of receipts queued %v batches, want 1", first)
	}

	// Drain it the way the execute thread would, then replay.
	node.buffer.BatchExecute()
	receipts()

	if again := len(node.buffer.BatchExecute()); again != 0 {
		t.Errorf("replaying the receipts of a decided round queued %v more batches, want 0: one round writes one block",
			again)
	}
}
