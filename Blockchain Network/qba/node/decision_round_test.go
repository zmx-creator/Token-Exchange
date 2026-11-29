package node

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/mocks/common/multichannel"
	cb "github.com/hyperledger/fabric/protos/common"
)

// protocol_description.pdf sec. IV.A works out what happens when the master is
// unfaithful: the honest lieutenants all end up holding the same conflicting set,
// so they all reach the same decision, the default output. That agreement is a
// consensus; the value agreed on is not an order, so the block carries only a
// delta marker and no chaincode invocation. The protocol also requires a reply
// from every node, so the decision has to be answered rather than withheld, and
// a round whose honest backups answered the same way must close cleanly, without
// an abort and without a restart.

// collectDecision feeds the master the decision receipts of the backups, in the
// order they arrive over HTTP, and returns what the round ended up deciding.
func collectDecision(t *testing.T, node *Node, commit string) (decided string, written bool) {
	t.Helper()
	for _, id := range []message.Identify{1, 2, 3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID:         id,
			SenderID:   id,
			CommitType: commit,
			Digest:     messageValue(0x5a),
		})
	}
	_, _, _, _, now, _ := round.snapshot()
	return now, len(node.buffer.BatchExecute()) > 0
}

// A fresh master with one open round, the state a round is in when the receipts
// start arriving. The round holds a batch and the digest of that batch, because a
// master that signed a digest over a different payload is not an honest master and
// would make every test here about the wrong thing.
func openRound(node *Node) {
	faults.clear()
	round.resetBatch()
	round.markDecided("")
	node.buffer.ClearQBACommitMsg()
	node.ConsensusCount = 7
	node.IsConsensusRunning = true
	node.QBAMainMessage = []message.QBAMessage{signedRound()}
	premiseReported = -1
}

// The default decision is a consensus, so the round closes on it: decided =
// delta, no transaction is queued, and one delta marker block is appended.
func TestDefaultDecisionsWriteOneMarkerBlock(t *testing.T) {
	node := fiveCluster()
	openRound(node)
	node.QBAMainMessage[0].Message.Requests[0].Op.ChannelID = "mychannel"
	support := &multichannel.ConsenterSupport{
		ChainIDVal: "mychannel",
		Blocks:     make(chan *cb.Block, 1),
	}
	node.supports["mychannel"] = support

	decided, written := collectDecision(t, node, CommitDecisionDefault)

	if decided != "delta" {
		t.Errorf("round decided %q, want \"delta\": sec. IV.A has every honest backup decide the default output", decided)
	}
	if written {
		t.Errorf("the default decision queued a transaction for execution: delta has no order to execute")
	}
	select {
	case block := <-support.Blocks:
		if block == nil || block.Data == nil || len(block.Data.Data) != 1 {
			t.Errorf("delta block must carry one channel-header marker envelope: %#v", block)
		}
	default:
		t.Errorf("the default decision committed no block: a reached consensus must advance the ledger")
	}
}

// Every orderer must construct the same marker envelope for the same delta
// window. If the marker contains the local node id, each orderer writes a
// different block hash at the same height: a fork that a height-only check
// cannot see.
func TestDeltaMarkerIsIdenticalOnEveryNode(t *testing.T) {
	a := fiveCluster()
	b := fiveCluster()
	b.id = 1
	a.ConsensusCount = 7
	b.ConsensusCount = 7

	left := a.deltaDecisionEnvelope("mychannel", 7)
	right := b.deltaDecisionEnvelope("mychannel", 7)
	if !bytes.Equal(left.Payload, right.Payload) {
		t.Errorf("delta marker differs between nodes: orderers would write different block hashes")
	}
}

// Closing the round has to release it. A round that stays open after an agreed
// default decision would be restarted by the watchdog, which is precisely how the
// old code turned the consensus of sec. IV.A into a fake failure.
func TestDefaultDecisionReleasesTheRoundInsteadOfAbandoningIt(t *testing.T) {
	node := fiveCluster()
	openRound(node)
	before := counters()

	collectDecision(t, node, CommitDecisionDefault)

	if node.IsConsensusRunning {
		t.Errorf("the round is still held open after its honest backups agreed")
	}
	// The counters are life-time totals, so a test asserts what this close cost.
	// The watchdog restarts and drops only a round it never managed to close, and
	// closing one on an agreed decision must cost neither.
	after := counters()
	if after.attempt-before.attempt != 0 || after.restarts-before.restarts != 0 || after.dropped-before.dropped != 0 {
		t.Errorf("this close cost attempt+%v restarts+%v dropped+%v, want nothing: a consensus was reached",
			after.attempt-before.attempt, after.restarts-before.restarts, after.dropped-before.dropped)
	}
	if after.attempt != 0 {
		t.Errorf("a round is still open after its decision was collected, so the watchdog would restart it")
	}
	// The key rows of this window were consumed without writing a block, so the
	// next batch must start on the window after it. One-time keys cannot sign a
	// second message.
	if node.ConsensusCount != 8 {
		t.Errorf("key window = %v, want 8: the rows of window 7 were consumed by the closed round", node.ConsensusCount)
	}
}

// The CA is not the master and does not own the key window, but it keeps the
// same ledger. If the last default-decision receipt is lost in flight, the
// master's close notice must still make the CA append the deterministic marker
// block before the reset moves the window; otherwise every later height is one
// block behind and the six-orderer demo is inconsistent.
func TestDeltaCloseMakesTheCAAppendItsMarkerBlock(t *testing.T) {
	node := fiveCluster()
	node.id = message.Identify(5)
	node.ConsensusCount = 7
	node.QBAMainMessage = []message.QBAMessage{signedRound()}
	node.QBAMainMessage[0].Message.Requests[0].Op.ChannelID = "mychannel"
	support := &multichannel.ConsenterSupport{
		ChainIDVal: "mychannel",
		Blocks:     make(chan *cb.Block, 1),
	}
	node.supports["mychannel"] = support

	request := httptest.NewRequest(http.MethodGet, "/roundreset?count=8&delta=1", nil)
	recorder := httptest.NewRecorder()
	node.handleRoundReset(recorder, request)

	if node.ConsensusCount != 8 {
		t.Errorf("key window = %v, want 8 after the close", node.ConsensusCount)
	}
	select {
	case block := <-support.Blocks:
		if block == nil || block.Data == nil || len(block.Data.Data) != 1 {
			t.Errorf("CA delta block must carry one marker envelope: %#v", block)
		}
	default:
		t.Errorf("the CA appended no delta block: it would stay one block behind the other orderers")
	}
}

// The last decision receipt and the master's close notice can reach the CA at
// the same instant. Both close the same delta round, so exactly one of them may
// append the marker block; two writes would leave the CA one block ahead of the
// rest of the cluster.
func TestConcurrentDeltaCloseWritesOneBlock(t *testing.T) {
	node := fiveCluster()
	node.id = message.Identify(5)
	node.ConsensusCount = 7
	support := &multichannel.ConsenterSupport{
		ChainIDVal: "mychannel",
		Blocks:     make(chan *cb.Block, 8),
	}
	node.supports["mychannel"] = support

	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			node.writeDeltaBlock(7, "concurrent close")
		}()
	}
	group.Wait()

	written := 0
	for {
		select {
		case <-support.Blocks:
			written++
		default:
			if written != 1 {
				t.Fatalf("concurrent delta closes appended %v blocks, want exactly 1", written)
			}
			return
		}
	}
}

// A delta receipt can still be in flight when the master's close notice moves
// the key window. It belongs to the window just closed, so it must not be
// counted against the next one and append a second marker block.
func TestLateDeltaReceiptAfterCloseWritesNoSecondBlock(t *testing.T) {
	node := fiveCluster()
	node.id = message.Identify(5)
	node.ConsensusCount = 7
	node.QBAMainMessage = []message.QBAMessage{signedRound()}
	node.QBAMainMessage[0].Message.Requests[0].Op.ChannelID = "mychannel"
	support := &multichannel.ConsenterSupport{
		ChainIDVal: "mychannel",
		Blocks:     make(chan *cb.Block, 8),
	}
	node.supports["mychannel"] = support

	recorder := httptest.NewRecorder()
	node.handleRoundReset(recorder, httptest.NewRequest(http.MethodGet, "/roundreset?count=8&delta=1", nil))

	for _, id := range []message.Identify{1, 2, 3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: CommitDecisionDefault,
			Digest: messageValue(0x5a),
		})
	}

	written := 0
	for {
		select {
		case <-support.Blocks:
			written++
		default:
			if written != 1 {
				t.Fatalf("a late delta receipt appended %v block(s) in total, want 1", written)
			}
			return
		}
	}
}

// The same close notice can be delivered twice. The second copy no longer
// advances the window, so it must not append a marker for the window it is
// already standing on: that was the live CA failure where every other orderer
// stayed at height 25 and the CA reached 26.
func TestDuplicateDeltaResetWritesNoSecondBlock(t *testing.T) {
	node := fiveCluster()
	node.id = message.Identify(5)
	node.ConsensusCount = 7
	node.QBAMainMessage = []message.QBAMessage{signedRound()}
	node.QBAMainMessage[0].Message.Requests[0].Op.ChannelID = "mychannel"
	support := &multichannel.ConsenterSupport{
		ChainIDVal: "mychannel",
		Blocks:     make(chan *cb.Block, 8),
	}
	node.supports["mychannel"] = support

	for range []int{1, 2} {
		node.handleRoundReset(httptest.NewRecorder(),
			httptest.NewRequest(http.MethodGet, "/roundreset?count=8&delta=1", nil))
	}

	written := 0
	for {
		select {
		case <-support.Blocks:
			written++
		default:
			if written != 1 {
				t.Fatalf("a repeated delta close appended %v block(s), want 1", written)
			}
			return
		}
	}
}

// A decision belongs to the window that was open when its receipts arrived.
// If the close notice has already moved ConsensusCount, the decision must be
// ignored rather than re-labelled as a decision of the next window.
func TestADeltaDecisionForAClosedWindowWritesNoBlock(t *testing.T) {
	node := fiveCluster()
	node.id = message.Identify(5)
	node.ConsensusCount = 8
	support := &multichannel.ConsenterSupport{
		ChainIDVal: "mychannel",
		Blocks:     make(chan *cb.Block, 8),
	}
	node.supports["mychannel"] = support

	if node.writeDeltaBlock(7, "late decision of the closed window") {
		t.Errorf("a delta block was written for a window that had already closed")
	}
	if written := len(support.Blocks); written != 0 {
		t.Errorf("closed window produced %v block(s), want 0", written)
	}
}

// Order decisions are the ones that write a block, and they are collected by the
// same rule: the honest backups have to agree.
func TestOrderDecisionsWriteABlock(t *testing.T) {
	node := fiveCluster()
	openRound(node)

	decided, written := collectDecision(t, node, "all signature valid")

	if decided != "m" {
		t.Errorf("round decided %q, want \"m\"", decided)
	}
	if !written {
		t.Errorf("an order decision queued nothing: the block of the agreed batch has to be written")
	}
}

// Half of the honest backups is not agreement. Until every honest backup has
// answered, the round has decided nothing and nothing may be written.
func TestARoundIsNotDecidedUntilEveryHonestBackupAnswers(t *testing.T) {
	node := fiveCluster()
	openRound(node)

	for _, id := range []message.Identify{1, 2} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: CommitDecisionDefault,
		})
	}

	if _, _, _, _, decided, _ := round.snapshot(); decided != "" {
		t.Errorf("round decided %q after two of four backups answered, want undecided", decided)
	}
	if len(node.buffer.BatchExecute()) > 0 {
		t.Errorf("a half collected decision wrote a block")
	}
}

// A Byzantine backup answers too, as the protocol requires, but its answer is not
// evidence: the honest backups have to agree among themselves. With one backup
// injected, the agreement of the other three decides the round.
func TestInjectedBackupAnswersButDoesNotDecide(t *testing.T) {
	node := newCluster(5, 0)
	openRound(node)
	faults.set(2, FaultTamper)

	for _, id := range []message.Identify{1, 3, 4} {
		node.handleDecisionReceipt(&message.QBACommitMessage{
			ID: id, SenderID: id, CommitType: CommitDecisionDefault,
		})
	}

	if _, _, _, _, decided, _ := round.snapshot(); decided != "delta" {
		t.Errorf("round decided %q, want \"delta\" on the agreement of the three honest backups", decided)
	}
}

// A Byzantine backup answers too, and it is free to answer in a way that suits it:
// the theory constrains only the honest lieutenants (protocol_description.pdf
// sec. I.A). What it must not be able to do is decide for the others, in either
// direction. These two cases are the safety and the progress half of that claim.
//
// The receipts arrive one at a time and the round must stay undecided until the
// honest backups have all answered. Checking only the final outcome would let a
// tally that decides on the first receipt of any kind pass, since it happens to
// reach the same end state; the intermediate assertion is what pins the threshold.
func TestAnInjectedBackupCannotDecideForTheHonestOnes(t *testing.T) {
	for _, c := range []struct {
		name        string
		honest      string
		byzantine   string
		wantDecided string
		wantWritten bool
		why         string
	}{
		{
			name: "a forged order receipt cannot queue an execution",
			// The honest backups all decided the default output, so there is no
			// order to execute; one Byzantine "signature valid" must not queue one.
			honest: CommitDecisionDefault, byzantine: "all signature valid",
			wantDecided: "delta", wantWritten: false,
			why: "sec. IV.A has the honest lieutenants decide the default output",
		},
		{
			name: "a false default receipt cannot veto an honest order",
			// The honest backups all decided the order, so the batch commits; with
			// the veto of a faulty node the protocol would lose progress.
			honest: "all signature valid", byzantine: CommitDecisionDefault,
			wantDecided: "m", wantWritten: true,
			why: "sec. IV.B has the honest lieutenants decide the master's order",
		},
	} {
		node := newCluster(5, 0)
		openRound(node)
		faults.set(2, FaultTamper) // node 2 answers the other way round

		answer := func(id message.Identify, commit string) {
			node.handleDecisionReceipt(&message.QBACommitMessage{
				ID: id, SenderID: id, CommitType: commit, Digest: messageValue(0x5a),
			})
		}

		// The Byzantine answer comes first, so a tally that credited it would
		// decide the round before a single honest backup has answered.
		answer(2, c.byzantine)
		if _, _, _, _, decided, _ := round.snapshot(); decided != "" {
			t.Errorf("%v: the round decided %q on a Byzantine receipt alone, want undecided",
				c.name, decided)
		}

		// Two of the three honest backups is still not their agreement.
		answer(1, c.honest)
		answer(3, c.honest)
		if _, _, _, _, decided, _ := round.snapshot(); decided != "" {
			t.Errorf("%v: the round decided %q after two of three honest backups, want undecided",
				c.name, decided)
		}

		answer(4, c.honest)

		_, _, _, _, decided, _ := round.snapshot()
		if decided != c.wantDecided {
			t.Errorf("%v: round decided %q, want %q: %v", c.name, decided, c.wantDecided, c.why)
		}
		if written := len(node.buffer.BatchExecute()) > 0; written != c.wantWritten {
			t.Errorf("%v: transaction queued = %v, want %v", c.name, written, c.wantWritten)
		}
		faults.clear()
	}
}

// Every event a round produced has to be recorded against that round. The replay
// groups by round number, so an event written under the window that follows the
// closed round splits one round's story in two: the round that agreed on the
// default output looks unclosed, and a round that never ran appears on screen with
// one orphan event in it.
func TestClosingTheDefaultRoundRecordsItAgainstThatRound(t *testing.T) {
	node := fiveCluster()
	openRound(node) // the round being closed is window 7
	trace.clear()

	collectDecision(t, node, CommitDecisionDefault)

	const closed = 7
	if node.ConsensusCount != closed+1 {
		t.Fatalf("key window = %v, want %v: the closed round is still round %v",
			node.ConsensusCount, closed+1, closed)
	}
	for _, entry := range trace.all() {
		if entry.Round != closed {
			t.Errorf("event %q recorded against round %v, want %v: the round that decided is the round that closed",
				entry.Event, entry.Round, closed)
		}
	}
}
