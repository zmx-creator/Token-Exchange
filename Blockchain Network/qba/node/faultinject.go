package node

import (
	"log"
	"sync"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// Fault injection for the revision demo.
//
// Injectable roles are the master node S and the backup nodes R1..R(N-1).
// The CA is deliberately NOT injectable: the fault-tolerance statement
// N > f+1 with f_max = N-2 is derived under an honest CA
// (manuscript L382 "two honest participants (excluding the CA)").
//
// Silence is not offered as a fault. The QBA protocol requires every node to
// answer: a Byzantine node may answer dishonestly, but it may not stay silent,
// because a missing message stops the circular collection for every honest node.
// The two modes below are exactly the two the theory analyses, and the two the
// reviewer asked to see emulated:
//
//   equivocating_master  S signs a different value for each backup node
//                        (protocol_description.pdf sec. IV.A). The signatures
//                        are all genuine, so the CA rejects nothing and there is
//                        no restart; every honest backup gathers the same
//                        conflicting set F and reaches the same decision, the
//                        default output.
//   tampering_lieutenant a backup alters a message while forwarding it in the
//                        circular collection phase (sec. IV.B, FIG.21). The CA
//                        rejects the forged segment, that round is aborted and
//                        restarted, and the forged value never reaches a decision.
const (
	FaultNone = "none"
	//	FaultEquivocate only takes effect on the master node.
	FaultEquivocate = "equivocating_master"
	FaultTamper     = "tampering_lieutenant"
)

type faultConfig struct {
	lock   sync.Mutex
	mode   map[message.Identify]string
	rounds map[message.Identify]int // how many rounds this node already misbehaved
	// tampered records, per node, the key window (batch) in which it already
	// tampered. The fault therefore fires once per batch rather than once per
	// attempt: after the CA has caught it and the round has been restarted, the
	// same node behaves honestly, which is what FIG.21 describes.
	//
	// The attempt counter itself is only known to the master, so it cannot be
	// used here; ConsensusCount is the batch identifier every node agrees on.
	tampered map[message.Identify]int
}

var faults = &faultConfig{
	mode:     make(map[message.Identify]string),
	rounds:   make(map[message.Identify]int),
	tampered: make(map[message.Identify]int),
}

func (f *faultConfig) set(id message.Identify, mode string) {
	f.lock.Lock()
	defer f.lock.Unlock()
	if mode == FaultNone || mode == "" {
		delete(f.mode, id)
		delete(f.rounds, id)
		delete(f.tampered, id)
		return
	}
	f.mode[id] = mode
}

func (f *faultConfig) clear() {
	f.lock.Lock()
	defer f.lock.Unlock()
	f.mode = make(map[message.Identify]string)
	f.rounds = make(map[message.Identify]int)
	f.tampered = make(map[message.Identify]int)
}

func (f *faultConfig) get(id message.Identify) string {
	f.lock.Lock()
	defer f.lock.Unlock()
	if m, ok := f.mode[id]; ok {
		return m
	}
	return FaultNone
}

func (f *faultConfig) snapshot() map[message.Identify]string {
	f.lock.Lock()
	defer f.lock.Unlock()
	out := make(map[message.Identify]string, len(f.mode))
	for k, v := range f.mode {
		out[k] = v
	}
	return out
}

// shouldTamper reports whether this node should alter the message it is about to
// forward, and records that it did. It fires at most once per key window, so the
// restarted round of the same batch succeeds.
func (f *faultConfig) shouldTamper(id message.Identify, epoch int) bool {
	f.lock.Lock()
	defer f.lock.Unlock()
	if mode, ok := f.mode[id]; !ok || mode != FaultTamper {
		return false
	}
	if e, ok := f.tampered[id]; ok && e == epoch {
		return false
	}
	f.tampered[id] = epoch
	return true
}

func (n *Node) faultMode() string { return faults.get(n.id) }

func (n *Node) isFaulty() bool { return n.faultMode() != FaultNone }

// tamperOncePerBatch tells a backup node whether it should alter the message it
// is about to forward in the circular collection phase.
func (n *Node) tamperOncePerBatch() bool {
	if n.GetCAID() == n.id {
		return false
	}
	return faults.shouldTamper(n.id, n.ConsensusCount)
}

// equivocationBase returns the digest the master should derive per-recipient
// values from. It falls back to the locally stored main message when the round
// base was not recorded (for example after a restart of the master process).
func (n *Node) equivocationBase() []byte {
	if len(n.roundBaseDigest) >= message.MessageLength {
		return n.roundBaseDigest
	}
	if len(n.QBAMainMessage) > 0 {
		return n.QBAMainMessage[0].Digest
	}
	return nil
}

// equivocatedDigest returns the value the master should sign for a given
// recipient, or the untouched digest when the master is honest.
// Only the leading bits of the message are flipped: the result is still a
// well formed digest, so the QDS signature over it verifies normally.
func (n *Node) equivocatedDigest(digest []byte, recipient message.Identify) []byte {
	if n.faultMode() != FaultEquivocate {
		return digest
	}
	if len(digest) < message.MessageLength {
		return digest
	}
	out := make([]byte, len(digest))
	copy(out, digest)
	// Distinct value per recipient, so F contains one distinct message per
	// backup node. The digest is a sequence of bits stored one per byte, so the
	// tampering stays inside {0,1} and the result is still a well formed digest.
	for k := 0; k < 4; k++ {
		if recipient&(1<<uint(k)) != 0 {
			out[k] ^= 1
		}
	}
	log.Printf("[FaultInject] master %v equivocates towards backup %v (digest prefix %v)",
		n.id, recipient, out[:4])
	return out
}

// tamperedDigest flips bits inside the segment this node forwards, emulating a
// lieutenant that alters the collected message.
func (n *Node) tamperedDigest(digest []byte) []byte {
	if len(digest) < message.MessageLength {
		return digest
	}
	out := make([]byte, len(digest))
	copy(out, digest)
	pos := len(out) - message.MessageLength // first byte of the newest segment
	for k := 0; k < 4; k++ {
		out[pos+k] ^= 1
	}
	log.Printf("[FaultInject] backup %v tampered the forwarded segment (bytes %v..%v)",
		n.id, pos, pos+3)
	return out
}

// isInjected reports whether the operator configured any fault for this node.
// The demo uses it to separate the honest participants from the injected ones;
// see the note on honestBackupCount in decide.go.
func (f *faultConfig) isInjected(id message.Identify) bool {
	f.lock.Lock()
	defer f.lock.Unlock()
	_, ok := f.mode[id]
	return ok
}
