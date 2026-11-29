package node

import (
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// The tally is what authorises a block, so everything that reaches it has to be a
// receipt of the round the tally is collecting. Two things were checked before this
// and one was not: the sender has to be a backup, and its receipt has to be of one
// of the two kinds. Neither check says the receipt belongs to *this* round.
//
// Why that matters here rather than in general: a round whose receipts never
// arrived is closed by the watchdog, which clears QBAMainMessage. A receipt of that
// round still on the wire then arrives against a fresh round, and the master would
// count it towards a decision it has nothing to sign. The commit message carries the
// QDS counter of the round that produced it (message.QdsNum), and the master records
// the counter of the round it opened, so the two can be matched without inventing
// any protocol step: PD defines the gathering round as the unit the signatures
// belong to ("the gathering round initiated by R_i is aborted and restarted").

// The tally counts lieutenants, not messages: unanimity means every honest backup
// answered, so one backup cannot reach the threshold by answering several times, and
// several backups cannot be represented by one id. The buffer is keyed by the sender
// id for exactly this reason, and this is the property the claim "one faulty backup
// cannot forge the confirmations that write a block" rests on.
func TestReceiptsAreCountedPerBackupNotPerMessage(t *testing.T) {
	node := fiveCluster()
	openRound(node)

	// One backup answers three times, and a second backup answers once.
	for range []int{1, 2, 3} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: 1, SenderID: 1, CommitType: CommitDecisionDefault, Digest: messageValue(0x5a),
		})
	}
	node.handleDecisionReceipt(&message.QBACommitMessage{
		ID: 2, SenderID: 2, CommitType: CommitDecisionDefault, Digest: messageValue(0x5a),
	})

	if got := node.HonestReceiptCount(CommitDecisionDefault); got != 2 {
		t.Errorf("HonestReceiptCount() = %v from four messages by two backups, want 2: the tally counts backups", got)
	}
	if _, _, _, _, decided, _ := round.snapshot(); decided != "" {
		t.Errorf("two backups decided the round by sending four receipts, want undecided")
	}

	// The remaining two honest backups complete it, one receipt each.
	for _, id := range []message.Identify{3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: CommitDecisionDefault, Digest: messageValue(0x5a),
		})
	}
	if _, _, _, _, decided, _ := round.snapshot(); decided != "delta" {
		t.Errorf("round decided %q once every backup had answered once, want \"delta\"", decided)
	}
}

// A set of receipts arriving when no round is open has nothing to decide: this
// process holds no signed message to execute. Indexing QBAMainMessage
// unconditionally in that situation killed a running orderer during the audit. No
// attacker is needed: the watchdog closes an abandoned round and clears the buffers
// while its backups' answers are still on the wire.
//
// "Ignored" is asserted on the round state, not only on the absence of a crash. An
// earlier version of this test passed while the guard was removed, because a later
// check happened to stop the write; the tally had still run and still recorded a
// decision for a round that no longer existed.
func TestAReceiptWithNoOpenRoundNeitherDecidesNorCrashes(t *testing.T) {
	for _, commit := range []string{CommitDecisionDefault, "all signature valid"} {
		node := fiveCluster()
		openRound(node)

		// What a closed round leaves behind: no round state at all.
		node.resetConsensusState()
		round.resetBatch()
		if len(node.QBAMainMessage) > 0 {
			t.Fatalf("the fixture does not model a closed round: the main message is still held")
		}
		window := node.ConsensusCount

		// Every backup answers, so the tally does reach its threshold. A panic would
		// end the test binary, so it is caught and named as what it is.
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf("receipt %q with no open round panicked: %v", commit, recovered)
				}
			}()
			for _, id := range []message.Identify{1, 2, 3, 4} {
				node.handleDecisionReceipt(&message.QBACommitMessage{
					ID: id, SenderID: id, CommitType: commit,
					Digest: messageValue(0x5a), QdsNum: 1,
				})
			}
		}()

		if written := len(node.buffer.BatchExecute()); written > 0 {
			t.Errorf("receipt %q with no open round queued %v batches, want none", commit, written)
		}
		if _, _, _, _, decided, _ := round.snapshot(); decided != "" {
			t.Errorf("receipt %q with no open round recorded decision %q, want none: the round is closed",
				commit, decided)
		}
		if node.ConsensusCount != window {
			t.Errorf("receipt %q with no open round moved the key window %v -> %v, want it untouched",
				commit, window, node.ConsensusCount)
		}
	}
}

// A backup decides for itself and must not also tally: if it accepted its own
// receipt, the first honest answer would look like unanimity.
func TestABackupDoesNotTallyReceipts(t *testing.T) {
	node := fiveCluster()
	node.id = 2
	openRound(node)

	for _, id := range []message.Identify{1, 3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: CommitDecisionDefault,
			Digest: messageValue(0x5a),
		})
	}

	if _, _, _, _, decided, _ := round.snapshot(); decided != "" {
		t.Errorf("a backup ran the tally and decided %q, want it to leave the decision to the master", decided)
	}
	if written := len(node.buffer.BatchExecute()); written > 0 {
		t.Errorf("a backup queued %v batches through the tally, want none: only its own decision may do that", written)
	}
}
