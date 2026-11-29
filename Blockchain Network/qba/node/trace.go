package node

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// LogQDSKeys suppresses the QDS key material that the original implementation
// printed at every step. A log containing the signer, forwarder and verifier
// shares lets anyone reconstruct the restored key and forge a QDS signature,
// which would contradict the information-theoretic unforgeability the
// manuscript claims. Set QBA_LOG_KEYS=1 to restore the original output while
// debugging.
var LogQDSKeys = os.Getenv("QBA_LOG_KEYS") == "1"

// logKeyTriple prints a placeholder unless key logging was explicitly enabled.
func (n *Node) logKeyTriple(prefix string) {
	if LogQDSKeys {
		log.Printf(prefix+" QDS key X:%v Y:%v Z:%v", n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z)
		return
	}
	log.Printf(prefix + " fetched its QDS key triple (suppressed)")
}

// A small ring buffer of protocol events, exposed through the admin endpoint so
// the demo page can render one round of the circular QBA protocol step by step:
// who signed, who forwarded, what the CA decided, and what D returned.
//
// Only identifiers are recorded (never QDS key material): the original code
// printed the signer/forwarder/verifier keys to stdout, which would let anyone
// reading the log forge a QDS signature.
type traceEntry struct {
	Seq       int                 `json:"seq"`
	Time      string              `json:"time"`
	Round     int                 `json:"round"`
	Attempt   int                 `json:"attempt"`
	Node      message.Identify    `json:"node"`
	Phase     string              `json:"phase"`
	Signer    message.Identify    `json:"signer"`
	Forwarder message.Identify    `json:"forwarder"`
	Verifier  message.Identify    `json:"verifier"`
	QDSNum    int                 `json:"qdsnum"`
	Event     string              `json:"event"`
	Verdict   string              `json:"verdict,omitempty"`
	Reason    string              `json:"reason,omitempty"`
	ValueTag  string              `json:"value_tag,omitempty"`
}

type traceBuffer struct {
	lock   sync.Mutex
	entries []traceEntry
	seq    int
	limit  int
}

var trace = &traceBuffer{limit: 4000}

func (t *traceBuffer) add(e traceEntry) {
	t.lock.Lock()
	defer t.lock.Unlock()
	t.seq++
	e.Seq = t.seq
	t.entries = append(t.entries, e)
	if len(t.entries) > t.limit {
		t.entries = t.entries[len(t.entries)-t.limit:]
	}
}

func (t *traceBuffer) all() []traceEntry {
	t.lock.Lock()
	defer t.lock.Unlock()
	out := make([]traceEntry, len(t.entries))
	copy(out, t.entries)
	return out
}

func (t *traceBuffer) clear() {
	t.lock.Lock()
	defer t.lock.Unlock()
	t.entries = t.entries[:0]
}

// tagOf returns a short stable tag for a message value so the UI can colour the
// four rings without shipping 4096-byte digests over HTTP. Equal messages always
// get the same tag, which is all the page needs to show F = {m, m, m, m}.
func (n *Node) tagOf(digest []byte) string {
	if len(digest) < message.MessageLength {
		return "?"
	}
	return hex.EncodeToString(digest[:4])
}

func (n *Node) traceEvent(phase, event string, signer, forwarder, verifier message.Identify, qdsnum int) {
	trace.add(traceEntry{
		Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
		Node: n.id, Phase: phase, Signer: signer, Forwarder: forwarder,
		Verifier: verifier, QDSNum: qdsnum, Event: event,
	})
}

func (n *Node) traceVerdict(phase, verdict, reason string, signer, forwarder, verifier message.Identify, qdsnum int, value []byte) {
	trace.add(traceEntry{
		Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
		Node: n.id, Phase: phase, Signer: signer, Forwarder: forwarder,
		Verifier: verifier, QDSNum: qdsnum, Event: "ca_verdict",
		Verdict: verdict, Reason: reason, ValueTag: n.tagOf(value),
	})
}

// verifiedSegment returns the message the CA checked for one segment. In the
// broadcast phase the digest is the message on its own; in the circular
// collection phase it is followed by the signature factors, so only the leading
// MessageLength bytes are the value. The tag exists purely so the demo page can
// colour the values of one round: no key material is ever recorded.
func (n *Node) verifiedSegment(msg *message.QBAForwardMessage) []byte {
	value := msg.Digest
	// Same rule as the verification above: a segment signed by a backup carries
	// the two key factors after the message, the master's does not.
	if msg.SenderID != n.GetPrimary() && len(value) > 2*message.KeyLength {
		value = value[:len(value)-2*message.KeyLength]
	}
	if len(value) > message.MessageLength {
		value = value[:message.MessageLength]
	}
	return value
}

// verifyReason names, in the manuscript's terms, why the CA accepted or
// rejected one segment. A rejected segment aborts and restarts the round
// (protocol_description.pdf sec. IV, FIG.21).
func verifyReason(commitresult string) string {
	switch commitresult {
	case "verify succeed":
		return "current signature valid; recorded signatures unchanged"
	case "verify failed":
		return "current signature invalid (message altered after signing)"
	default:
		return commitresult
	}
}

// noteDrop records that a batch was abandoned after the retry budget ran out.
func (t *traceBuffer) noteDrop(roundNum int, attempts int, by message.Identify) {
	t.add(traceEntry{
		Time: timeNowString(), Round: roundNum, Attempt: attempts, Node: 0,
		Phase: "liveness", Event: "batch_dropped",
		Reason: fmt.Sprintf("%s (node %v)", logReason(by), by),
	})
}

// logReason explains which injected fault abandoned the round.
func logReason(by message.Identify) string {
	if by == 0 {
		return "round timeout (no CA verdict or missing message)"
	}
	return "backup node did not complete the round"
}
