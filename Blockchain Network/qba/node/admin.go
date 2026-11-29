package node

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

func timeNowString() string { return time.Now().Format("2006-01-02 15:04:05.000") }

// rejectIfRoundOpen refuses a fault change while the master has a round in
// flight. Only the master runs the retry budget, so only it can answer whether
// a round is open, and every fault request reaches it first before being
// relayed to the other orderers. force=1 bypasses the check so the demo can
// always recover from a wedged round.
func (n *Node) rejectIfRoundOpen(r *http.Request) error {
	if r.URL.Query().Get("force") == "1" || n.id != n.GetPrimary() {
		return nil
	}
	if n.IsConsensusRunning || round.currentAttempt() > 0 {
		return errors.New("a round is in flight: wait for it to settle, or pass force=1")
	}
	return nil
}

// statusPayload is what the demo page polls. The fault-tolerance numbers are all
// computed here rather than on the page: N, f_max and whether the precondition
// holds have one definition, in the cluster that enforces them, so the page
// cannot show a bound the cluster does not apply.
type statusPayload struct {
	NodeID             message.Identify  `json:"node_id"`
	IsPrimary          bool              `json:"is_primary"`
	IsCA               bool              `json:"is_ca"`
	FaultMode          string            `json:"fault_mode"`
	N                  int               `json:"n"`
	FMax               int               `json:"f_max"`
	Injected           int               `json:"injected"`
	HonestParticipants int               `json:"honest_participants"`
	HonestBackups      int               `json:"honest_backups"`
	PremiseHolds       bool              `json:"premise_holds"`
	CAID               message.Identify  `json:"ca_id"`
	Round              int               `json:"round"`
	Attempt            int               `json:"attempt"`
	Restarts           int               `json:"restarts"`
	Dropped            int               `json:"dropped"`
	KeyEpoch           int               `json:"key_epoch"`
	Decided            string            `json:"decided"`
	Running            bool              `json:"consensus_running"`
	BlockHeight        map[string]uint64 `json:"block_height"`
}

func (n *Node) writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("[Admin] encode error: %v", err)
	}
}

// lastFaultySuspect attributes an abandoned round to an injected node when one
// is configured, so the page can name the trigger instead of blaming everyone.
func (n *Node) lastFaultySuspect() message.Identify {
	for id, mode := range faults.snapshot() {
		if mode == FaultTamper {
			return id
		}
	}
	if n.faultMode() == FaultEquivocate {
		return n.id
	}
	return 0
}

func (n *Node) handleStatus(w http.ResponseWriter, r *http.Request) {
	roundAttempt, restarts, dropped, epoch, decided, _ := round.snapshot()

	injected := n.faultCount()

	heights := make(map[string]uint64)
	for chain, support := range n.supports {
		// Height() is the number of blocks on the ledger. Sequence() is the
		// config sequence and stays at 3 for a normal channel, which is not
		// what the demo page has to show.
		heights[chain] = support.Height()
	}

	n.writeJSON(w, statusPayload{
		NodeID:    n.id,
		IsPrimary: n.id == n.GetPrimary(),
		IsCA:      n.id == n.GetCAID(),
		FaultMode: n.faultMode(),
		// N counts participating user nodes (master + backups); the CA is
		// excluded, matching manuscript L382 "two honest participants
		// (excluding the CA)" and f_max = N-2.
		N:        n.participantCount(),
		FMax:     n.fMax(),
		Injected: injected,
		// HonestParticipants is N - f: the mechanism needs at least two of them,
		// so PremiseHolds is false exactly when the page has to say that the
		// protocol makes no claim.
		HonestParticipants: n.participantCount() - injected,
		HonestBackups:      n.honestBackupCount(),
		PremiseHolds:       n.premiseHolds(),
		CAID:               n.GetCAID(),
		Round:              n.ConsensusCount,
		Attempt:            roundAttempt,
		Restarts:           restarts,
		Dropped:            dropped,
		KeyEpoch:           epoch,
		Decided:            decided,
		Running:            n.IsConsensusRunning,
		BlockHeight:        heights,
	})
}

func (n *Node) handleTrace(w http.ResponseWriter, r *http.Request) {
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, _ = strconv.Atoi(v)
	}
	all := trace.all()
	if limit > 0 && len(all) > limit {
		all = all[len(all)-limit:]
	}
	n.writeJSON(w, all)
}

func (n *Node) handleTraceClear(w http.ResponseWriter, r *http.Request) {
	trace.clear()
	n.writeJSON(w, map[string]bool{"ok": true})
}

// handleFault sets or clears the injected fault for one node.
// POST /fault?node=3&mode=tampering_lieutenant   (mode=none clears it)
// POST /fault?clear=all
//
// The CA is rejected on purpose: making it malicious would void every
// fault-tolerance statement in the paper.
func (n *Node) handleFault(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("clear") == "all" {
		// Changing the fault set while a round is open makes the orderers
		// disagree about how the batch in flight should behave: one can commit
		// while another aborts, which writes divergent blocks and forks the
		// ledger. The master owns the retry budget, so it is the one that knows
		// whether a round is open. force=1 overrides this for recovery.
		if err := n.rejectIfRoundOpen(r); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		faults.clear()
		n.resetConsensusState()
		n.broadcastRoundReset(n.ConsensusCount + 1)
		round.resetBatch()

		// Clearing must reach every process, exactly like setting a fault:
		// otherwise a fault armed during an earlier scenario silently stays
		// active on the other orderers and corrupts every later round.
		if r.URL.Query().Get("fanout") != "0" {
			for other, addr := range n.table {
				if other == n.id {
					continue
				}
				go SendPost([]byte("{}"), addr+"/fault?clear=all&fanout=0")
			}
		}

		n.writeJSON(w, map[string]interface{}{"ok": true, "faults": faults.snapshot()})
		return
	}

	idRaw := q.Get("node")
	id64, err := strconv.ParseUint(idRaw, 10, 64)
	if err != nil {
		http.Error(w, "node=<id> is required", http.StatusBadRequest)
		return
	}
	id := message.Identify(id64)
	if _, ok := n.table[id]; !ok {
		http.Error(w, "unknown node id", http.StatusBadRequest)
		return
	}
	if id == n.GetCAID() {
		http.Error(w, "the CA is not injectable: N>f+1 assumes an honest CA", http.StatusBadRequest)
		return
	}

	mode := q.Get("mode")
	if mode == "" {
		// An absent mode must not silently clear the fault: that made a
		// malformed request look like a successful injection.
		http.Error(w, "mode= is required (none|equivocating_master|tampering_lieutenant)", http.StatusBadRequest)
		return
	}
	switch mode {
	case FaultNone, FaultEquivocate, FaultTamper:
	default:
		http.Error(w, "mode must be none|equivocating_master|tampering_lieutenant", http.StatusBadRequest)
		return
	}
	if id == n.GetPrimary() && mode != FaultNone && mode != FaultEquivocate {
		http.Error(w, "the master only supports equivocating_master", http.StatusBadRequest)
		return
	}
	if id != n.GetPrimary() && mode == FaultEquivocate {
		http.Error(w, "equivocating_master only applies to the master node", http.StatusBadRequest)
		return
	}
	if err := n.rejectIfRoundOpen(r); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	faults.set(id, mode)
	log.Printf("[FaultInject] node %v mode=%v (set on the request to orderer %v)", id, mode, n.id)

	// Fault configuration is per process: the node that must misbehave has to
	// hold it locally. Broadcast so the caller only has to POST once, to any
	// orderer. The relayed requests carry fanout=0, otherwise every receiver
	// would broadcast again and the orderers would flood each other.
	if r.URL.Query().Get("fanout") != "0" {
		for other, addr := range n.table {
			if other == n.id {
				continue
			}
			go SendPost([]byte("{}"), addr+("/fault?node="+strconv.FormatUint(uint64(id), 10)+
				"&mode="+mode+"&fanout=0"))
		}
	}

	n.writeJSON(w, map[string]interface{}{"ok": true, "faults": faults.snapshot()})
}

// handleFaultList reports every currently injected node. Fault settings are
// per-process; because /fault broadcasts, reading the node that was posted to
// is enough, but the page still queries all of them to confirm consistency.
func (n *Node) handleFaultList(w http.ResponseWriter, r *http.Request) {
	n.writeJSON(w, map[string]interface{}{
		"self":       n.id,
		"self_mode":  n.faultMode(),
		"faults":     faults.snapshot(),
		"ca_id":      n.GetCAID(),
		"injectable": n.injectableIDs(),
	})
}

func (n *Node) injectableIDs() []message.Identify {
	out := make([]message.Identify, 0, len(n.table))
	for id := range n.table {
		if id != n.GetCAID() {
			out = append(out, id)
		}
	}
	return out
}

// adminHandlers is registered by the http server on every orderer.
//
// RoundResetEntry asks an orderer to reset the collection ring and, when told
// to, move to a new QDS key window. The master owns the retry budget, so only
// it decides when a round is abandoned; every other node must follow the same
// key window or its verifications would diverge from the CA's. The target
// window is carried as an absolute round number, which makes repeated or
// duplicated orders idempotent and a lost order harmless (the next one wins).
const RoundResetEntry = "/roundreset"

// handleRoundReset resets this node's ring state and moves it to the requested
// key window when that window is ahead of the current one.
func (n *Node) handleRoundReset(w http.ResponseWriter, r *http.Request) {
	target, _ := strconv.ParseUint(r.URL.Query().Get("count"), 10, 32)
	// The decision tally and this reset both close the same window. Holding the
	// lock across the delta write and the move means a receipt cannot finish its
	// tally after ConsensusCount has advanced and append the marker to the next
	// window instead of the one that was decided.
	n.roundCloseMu.Lock()
	defer n.roundCloseMu.Unlock()
	advances := target > 0 && uint64(n.ConsensusCount) < target
	// A delta close carries one deterministic marker block. The master appends
	// its copy before sending this reset; every peer that did not already append
	// its own copy does so here, before the key window moves. The write is
	// idempotent for the window, so a backup that already committed delta is
	// unaffected and the CA cannot be left one block behind when a final
	// decision receipt is lost in flight.
	if advances && r.URL.Query().Get("delta") == "1" {
		n.writeDeltaBlock(int(target)-1, "D(F)=delta: delta marker decision block appended while closing the round")
	}

	n.buffer.ClearQBACommitMsg()
	n.QBAMessageBackup = n.QBAMessageBackup[:0]
	if advances {
		// The round is over. A decision receipt still in flight must not be
		// counted against the next window: the receipt handler treats a held
		// round message as the only evidence that a round is still open, and
		// without this a late delta receipt appended a second marker block one
		// window later, leaving this node ahead of the rest of the cluster.
		n.QBAMainMessage = n.QBAMainMessage[:0]
		n.roundSendContent = nil
		n.roundBaseDigest = nil
	}

	if advances {
		n.ConsensusCount = int(target)
		log.Printf("[Round] key window moved to ConsensusCount=%v as ordered by the master", n.ConsensusCount)
	}
	n.IsConsensusRunning = false

	n.writeJSON(w, map[string]interface{}{"ok": true, "consensus_count": n.ConsensusCount})
}

func (n *Node) adminHandlers() map[string]func(http.ResponseWriter, *http.Request) {
	return map[string]func(http.ResponseWriter, *http.Request){
		"/status":       n.handleStatus,
		"/trace":        n.handleTrace,
		"/trace/clear":  n.handleTraceClear,
		"/fault":        n.handleFault,
		"/fault/list":   n.handleFaultList,
		RoundResetEntry: n.handleRoundReset,
	}
}
