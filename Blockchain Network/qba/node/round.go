package node

import (
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/server"
)

// Round management: bounded retry, abort and restart, batch drop.
//
// The manuscript requires that a failed verification makes the round started by
// R_i "abort and restarted" (protocol_description.pdf sec. IV, FIG.21). The
// original implementation had no such path: the only reset of
// IsConsensusRunning happened after a block was written (reply.go), so any
// detected failure or missing message stalled the orderer forever.
//
// Here a round is tracked with an attempt counter and a deadline. When the
// deadline passes the round is aborted; it is retried up to maxRoundAttempts
// times, after which the batch is dropped (no block is written) and the QDS key
// window is advanced so that the next batch never reuses key rows already
// consumed by the dropped batch. Reusing a key row to sign a second message
// would break the one-time-use assumption behind epsilon_QDS.
const (
	// An honest round finishes in a few hundred milliseconds, so this timeout is
	// already an order of magnitude of slack; it also keeps the worst case
	// (the whole retry budget consumed) inside one minute.
	roundTimeout      = 6 * time.Second
	roundWatchdogTick = 1 * time.Second

	// minRoundAttempts keeps the retry budget meaningful on a very small
	// topology, where len(table) alone would allow almost no restarts.
	minRoundAttempts = 3
)

type roundState struct {
	lock sync.Mutex

	// attempt of the currently open round, 1-based. 0 means no round open.
	attempt  int
	deadline time.Time
	opened   time.Time

	// restarts counts aborts of the current batch, initiator is the backup node
	// whose verification failure (or silence) caused them.
	restarts  int
	initiator message.Identify

	// dropped counts batches discarded after the retry budget was exhausted.
	dropped int

	// keyEpoch is added to ConsensusCount by the caller when the previous batch
	// consumed key rows without writing a block.
	keyEpoch int

	// aborted is set when the current attempt must not write a block.
	aborted bool

	// decided records the value D returned for the current round, for the UI.
	decided string
}

var round = &roundState{}

// ---- master side (node 0) -------------------------------------------------

func (rs *roundState) startRound() int {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.attempt++
	rs.opened = time.Now()
	rs.deadline = rs.opened.Add(roundTimeout)
	rs.aborted = false
	rs.decided = ""
	return rs.attempt
}

func (rs *roundState) resetBatch() {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.attempt = 0
	rs.aborted = false
	rs.decided = ""
}

// closeRound ends the batch of the round that just decided, while keeping the
// answer it reached.
//
// decided survives on purpose. It records what D returned for the round, and the
// round has only just finished: the page has to poll, and a round that agrees on
// the default output of sec. IV.A still has to be committed as a decision block,
// so clearing the decision at the moment of closing would leave that consensus
// with nothing visible. The next startRound clears it, which is when "the
// current round" genuinely changes.
func (rs *roundState) closeRound() {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.attempt = 0
	rs.aborted = false
}

func (rs *roundState) currentAttempt() int {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	return rs.attempt
}

func (rs *roundState) markDecided(v string) {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.decided = v
}

func (rs *roundState) markAborted(by message.Identify) {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.aborted = true
	rs.initiator = by
}

func (rs *roundState) noteRestart() {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.restarts++
}

func (rs *roundState) noteDropped() {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	rs.dropped++
	rs.keyEpoch++
}

func (rs *roundState) expired(now time.Time) bool {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	if rs.attempt == 0 {
		return false
	}
	return now.After(rs.deadline)
}

func (rs *roundState) snapshot() (attempt, restarts, dropped, keyEpoch int, decided string, initiator message.Identify) {
	rs.lock.Lock()
	defer rs.lock.Unlock()
	return rs.attempt, rs.restarts, rs.dropped, rs.keyEpoch, rs.decided, rs.initiator
}

// roundAttempt is the attempt index the local fault-injection hooks ask about.
func (n *Node) roundAttempt() int { return round.currentAttempt() }

// Key-window policy for the QDS one-time keys.
//
// ConsensusCount selects the block of key rows a round consumes
// (CalculateKeyLines: base = (ConsensusCount-1)*N + qdsnum, utils.go).
// It is incremented after a block is written (reply.go), and on every node, so
// all honest nodes stay in lock step.
//
// Two distinct outcomes are therefore handled differently:
//   * abort + restart of the *same* batch keeps ConsensusCount. The batch, and
//     hence its digest, is unchanged, so the round re-signs the identical
//     message with the identical keys and produces the identical signature.
//     One-time use is about "one key row signs one message", which still holds.
//     A restart therefore retransmits the stored bytes of the open round
//     (roundSendContent). It must never rebuild a batch from the request queue,
//     because that would sign a *different* digest with the same key rows.
//   * dropping a batch advances ConsensusCount on *every* node, so the next
//     (different) batch can never reuse key rows already consumed by the
//     dropped one. Reusing a key row for a second, different message is what
//     would break the epsilon_QDS argument.
//
// The advance is decided by the master and broadcast as an absolute target
// (broadcastRoundReset), because only the master runs the retry budget; letting
// each node expire its own timer would let the key windows of honest nodes
// drift apart.

// maxRoundAttempts is the retry budget of the open batch.
//
// One attempt can expose at most one misbehaving backup: the CA is the verifier
// of every QDS in the semi-centralised protocol, so it halts the chain at the
// first forged segment and the round is restarted. A batch with f tampering
// lieutenants therefore needs f+1 attempts to commit. The budget gives every
// participant one attempt plus one clean attempt at the end, i.e. N attempts,
// which covers exactly the range f <= f_max = N-2 that the manuscript claims:
// f_max+1 = N-1 < N. Beyond the bound the budget runs out and the batch is
// dropped instead of the orderer deadlocking.
func (n *Node) maxRoundAttempts() int {
	budget := len(n.table) - 1 // N: participants excluding the CA
	if budget < minRoundAttempts {
		budget = minRoundAttempts
	}
	return budget
}

// GetCAID is the certificate authority, i.e. the last entry of the node table.
// It is excluded from the fault-tolerance count and cannot be injected.
func (n *Node) GetCAID() message.Identify { return message.Identify(len(n.table) - 1) }

// IsBackup reports whether id is one of the backup nodes R1..R(N-1).
func (n *Node) IsBackup(id message.Identify) bool {
	return id != n.GetPrimary() && id != n.GetCAID()
}

// RoundWatchdog runs on every orderer. On the master it enforces the retry
// budget and drops the batch; elsewhere it only clears the local running flag so
// the node is ready for the next round.
func (n *Node) RoundWatchdog() {
	ticker := time.NewTicker(roundWatchdogTick)
	defer ticker.Stop()
	for range ticker.C {
		if n.id != n.GetPrimary() {
			continue
		}
		attempt := round.currentAttempt()
		if attempt == 0 || !round.expired(time.Now()) {
			continue
		}

		limit := n.maxRoundAttempts()

		// The round did not complete: abort it.
		round.noteRestart()
		round.markAborted(n.lastFaultySuspect())
		log.Printf("[Round] attempt %v/%v timed out -> abort and restart", attempt, limit)

		if attempt < limit {
			// Abort and restart the same round by retransmitting the exact bytes
			// that were already signed inside this key window.
			// Every other node must also drop the partial ring it collected,
			// otherwise a backup would decide using the previous attempt's data.
			// The reset is delivered synchronously *before* the retransmission:
			// both are plain HTTP posts, and if the restarted round arrived first
			// the reset would wipe the ring state the new attempt just built.
			n.broadcastRoundResetSync(n.ConsensusCount)
			n.resetRingState()
			round.startRound()
			n.retransmitRound()
			log.Printf("[Round] aborted and restarted, attempt %v/%v", round.currentAttempt(), limit)
			continue
		}

		// Retry budget exhausted: drop the batch, advance the key window on
		// every node, and let the next batch start a clean round.
		round.noteDropped()
		n.dropPendingBatch()
		droppedRound := n.ConsensusCount
		// Advance this node first so the order it broadcasts carries the new
		// absolute window; every other node then moves to the same value.
		n.ConsensusCount++
		log.Printf("[Round] key window advanced to ConsensusCount=%v", n.ConsensusCount)
		round.resetBatch()
		// The window change has to be *delivered* before the next round may
		// start, so it is ordered synchronously and the running flag is released
		// afterwards. The window number selects the QDS key row the CA verifies
		// against: a master that released the flag first could open the next
		// round while the CA was still on the previous window, and the first
		// segment of that round would then be checked against the keys of the
		// window before it and rejected as an altered message. The restart branch
		// above already orders its reset this way for the same reason.
		n.broadcastRoundResetSync(n.ConsensusCount)
		// Releasing the running flag is what lets the send thread open a new
		// round, so it is deliberately the last step.
		n.resetConsensusState()
		trace.noteDrop(droppedRound, attempt, n.lastFaultySuspect())
		log.Printf("[Round] retry budget exhausted -> batch dropped, key window advanced")
	}
}

// broadcastRoundResetSync posts the reset to every other orderer and waits for
// all of them, so the caller can order the reset before the retransmission.
func (n *Node) broadcastRoundResetSync(target int, delta ...bool) {
	appendDelta := len(delta) > 0 && delta[0]
	var wg sync.WaitGroup
	for id, addr := range n.table {
		if id == n.id {
			continue
		}
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			path := url + RoundResetEntry + "?count=" + strconv.Itoa(target)
			if appendDelta {
				path += "&delta=1"
			}
			SendPost([]byte("{}"), path)
		}(addr)
	}
	wg.Wait()
}

// broadcastRoundReset orders every other orderer to drop the collection ring it
// holds for the abandoned round and to align on the key window target.
//
// The target is an absolute ConsensusCount rather than an "advance by one"
// signal: a duplicated order is then idempotent, and a node that was briefly
// unreachable catches up on the next order instead of drifting behind the CA.
// target <= the node's current window means "keep your window", which is what a
// restart asks for; only a dropped batch passes a higher target.
func (n *Node) broadcastRoundReset(target int) {
	for id, addr := range n.table {
		if id == n.id {
			continue
		}
		go SendPost([]byte("{}"), addr+RoundResetEntry+"?count="+strconv.Itoa(target))
	}
}

// resetConsensusState releases the single global running flag together with the
// per-round buffers, so a stalled round cannot block the orderer forever.
func (n *Node) resetConsensusState() {
	n.IsConsensusRunning = false
	n.boundaryRound = false
	n.buffer.ClearQBACommitMsg()
	n.QBAMainMessage = n.QBAMainMessage[:0]
	n.QBAMessageBackup = n.QBAMessageBackup[:0]
	n.roundSendContent = nil
	n.roundBaseDigest = nil
}

// resetRingState clears the state of the collection ring but keeps the signed
// message of the open round, which is what a restart retransmits.
func (n *Node) resetRingState() {
	n.buffer.ClearQBACommitMsg()
	n.QBAMessageBackup = n.QBAMessageBackup[:0]
}

// retransmitRound resends the stored bytes of the open round, byte for byte
// unchanged, so the QDS key window stays valid for the restarted attempt.
func (n *Node) retransmitRound() {
	if len(n.roundSendContent) == 0 {
		log.Printf("[Round] no stored message to retransmit; the round is abandoned")
		return
	}
	go SendPost(n.roundSendContent, n.table[message.Identify(1)]+server.QBAMessageEntry)
	trace.add(traceEntry{
		Time: timeNowString(), Round: n.ConsensusCount, Attempt: round.currentAttempt(),
		Node: n.id, Phase: "liveness", Event: "restart",
		Reason: "retransmitted the same signed message",
	})
}

// dropPendingBatch discards the requests of the failed round. They are not
// retried: the demo shows the batch being abandoned instead of the orderer
// deadlocking, which is the behaviour the reviewers asked to see.
func (n *Node) dropPendingBatch() {
	dropped := n.buffer.SizeofRequestQueue()
	n.buffer.ClearRequestQueue()
	log.Printf("[Round] discarded %v pending requests of the dropped batch", dropped)
}

// premiseReported is the key window whose failing premise was already written to
// the trace. The send thread runs on a one second timer, so without this guard a
// single blocked batch would flood the trace buffer.
var premiseReported = -1

// notePremiseFailure reports once per key window that the batch is being run
// outside the precondition of the fault-tolerance statement. The requests stay
// in the queue: the caller opens one boundary round so the message rotation is
// visible, but no block is written and no consensus is claimed.
func notePremiseFailure(n *Node) {
	abandoned := n.buffer.SizeofRequestQueue()
	if premiseReported == n.ConsensusCount {
		return
	}
	premiseReported = n.ConsensusCount
	reason := fmt.Sprintf("N > f+1 does not hold (N=%v, f=%v): running the mechanism outside the guarantee to show why no honest agreement can be claimed; %v request(s) kept for the boundary round, no block will be written",
		n.participantCount(), n.faultCount(), abandoned)
	trace.add(traceEntry{
		Time: timeNowString(), Round: n.ConsensusCount, Attempt: 0,
		Node: n.id, Phase: "decision", Event: "premise_fails", Reason: reason,
	})
	log.Printf("[Round] %s", reason)
}
