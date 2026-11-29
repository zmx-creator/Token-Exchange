package node

import (
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// What D decides is a value: a digest, one of the elements of F. What gets written
// is the batch this process happens to hold. The manuscript's agreement claim is
// about the former ("identical inputs will result in the same output for all honest
// nodes", MS L378), the ledger is made of the latter, and nothing so far checked
// that they are the same batch.
//
// That gap is not hypothetical: a commander can sign one digest and hand each
// lieutenant a different payload. Every lieutenant then gathers the same set of
// digests, every honest lieutenant decides the same m, and each writes whatever it
// was handed privately. The ledgers fork while every node reports agreement, which
// is the exact failure the protocol exists to prevent.
//
// The check is not an added protocol step. The digest is defined as the value the
// signature covers, so a receiver can recompute it from the payload it holds and
// ask whether the two agree, before it commits anything.

// A batch of the demonstrated shape: two requests, so the digest actually depends on
// the payload rather than on padding.
func boundBatch(a, b uint64) message.Message {
	return message.Message{Requests: []*message.Request{
		{ID: message.Identify(a), TimeStamp: message.TimeStamp(a)},
		{ID: message.Identify(b), TimeStamp: message.TimeStamp(b)},
	}}
}

// The honest case: the digest the round signed is the digest of the batch held, so
// the order may be executed.
func TestAnOrderIsExecutedOnlyForTheBatchThatWasSigned(t *testing.T) {
	node := fiveCluster()
	openRound(node)

	batch := boundBatch(1, 2)
	signed, err := message.Digest(batch)
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	node.QBAMainMessage = []message.QBAMessage{{Digest: signed, Message: batch}}

	if got := node.batchHash(); len(got) == 0 {
		t.Fatalf("batchHash() returned nothing, so the binding cannot be checked")
	}

	for _, id := range []message.Identify{1, 2, 3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: "all signature valid", Digest: signed,
		})
	}
	if written := len(node.buffer.BatchExecute()); written != 1 {
		t.Errorf("queued %v batches for a consistent batch and digest, want 1", written)
	}
}

// The attack: one digest signed for everybody, a different payload handed to this
// node. The digests agree, so D returns an order, but the payload is not what the
// signatures cover, so this node must not write it. Writing it is the fork.
func TestAnOrderIsNotExecutedWhenThePayloadDiffersFromTheSignedDigest(t *testing.T) {
	node := fiveCluster()
	openRound(node)

	agreed := boundBatch(1, 2)
	signed, err := message.Digest(agreed)
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	// The payload this node was handed privately, under the same signed digest.
	node.QBAMainMessage = []message.QBAMessage{{Digest: signed, Message: boundBatch(9, 9)}}

	for _, id := range []message.Identify{1, 2, 3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: "all signature valid", Digest: signed,
		})
	}
	if written := len(node.buffer.BatchExecute()); written != 0 {
		t.Errorf("queued %v batches whose payload is not the value every honest node decided on, want 0: that is a fork",
			written)
	}
}

// The same binding on the backup side, where D is evaluated directly: a backup must
// execute only the value it decided, not whatever it was holding when the decision
// came round.
func TestABackupExecutesOnlyTheValueItDecided(t *testing.T) {
	node := fiveCluster()
	node.id = 1
	openRound(node)

	batch := boundBatch(3, 4)
	value, err := message.Digest(batch)
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}
	node.QBAMainMessage = []message.QBAMessage{{Digest: value, Message: batch}}

	// The gathered set, one element per backup node, all equal to the order.
	stride := message.MessageLength + 4*message.KeyLength
	accumulator := make([]byte, 0, 4*stride)
	for i := 0; i < 4; i++ {
		accumulator = append(accumulator, value...)
		accumulator = append(accumulator, make([]byte, 4*message.KeyLength)...)
	}
	node.QBAMessageBackup = []message.QBAForwardMessage{{Digest: accumulator}}

	node.handleExecute(&message.QBACommitMessage{ID: node.GetCAID(), SenderID: node.GetCAID()})

	if written := len(node.buffer.BatchExecute()); written != 1 {
		t.Errorf("backup queued %v batches after deciding the value of its own batch, want 1", written)
	}
}
