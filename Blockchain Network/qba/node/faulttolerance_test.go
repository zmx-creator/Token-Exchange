package node

import (
	"testing"

	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
)

// The expected values here come from the protocol statement rather than from the
// code under test: QBC_JSAC.tex L382 says the mechanism "requires only two honest
// participants (excluding the CA)", i.e. N > f+1, so five user nodes tolerate
// f_max = 3. See the theory baseline document, sections 2 and 7.

// The bound constrains the *number* of faults, not the roles that carry them, so
// a table of counts is the complete specification.
func TestPreconditionNeedsTwoHonestParticipants(t *testing.T) {
	cases := []struct {
		userNodes int
		faults    int
		holds     bool
		why       string
	}{
		{5, 0, true, "nothing injected"},
		{5, 1, true, "one fault"},
		{5, 3, true, "f = f_max: exactly two honest participants are left"},
		{5, 4, false, "one honest participant left, so L382 no longer applies"},
		{4, 2, true, "the four party example of protocol_description.pdf sec. IV"},
		{4, 3, false, "one honest participant left of four"},
		{3, 1, true, "small cluster, one fault"},
		{3, 2, false, "small cluster, two faults"},
	}
	for _, c := range cases {
		node := newCluster(c.userNodes, c.faults)
		if got := node.premiseHolds(); got != c.holds {
			t.Errorf("N=%v f=%v (%v): premiseHolds() = %v, want %v",
				c.userNodes, c.faults, c.why, got, c.holds)
		}
	}
	faults.clear()
}

// The page displays f_max, so it has to be the same number the precondition is
// derived from rather than a second expression of it.
func TestMaximalFaultCountIsNMinusTwo(t *testing.T) {
	cases := []struct {
		userNodes int
		want      int
	}{
		{3, 1},
		{4, 2},
		{5, 3},
		{7, 5},
	}
	for _, c := range cases {
		node := newCluster(c.userNodes, 0)
		if got := node.fMax(); got != c.want {
			t.Errorf("N=%v: fMax() = %v, want %v", c.userNodes, got, c.want)
		}
	}
}

// f_max is the largest count that still satisfies the precondition and the count
// above it is the first that does not. Tying the two together keeps the page
// honest: a slider must never quietly offer a value the protocol cannot support.
func TestMaximalFaultCountIsTheLargestSupportedOne(t *testing.T) {
	for _, n := range []int{3, 4, 5, 7} {
		max := newCluster(n, 0).fMax()

		node := newCluster(n, max)
		if !node.premiseHolds() {
			t.Errorf("N=%v: f = f_max = %v must satisfy the precondition", n, max)
		}

		node = newCluster(n, max+1)
		if node.premiseHolds() {
			t.Errorf("N=%v: f = %v is past f_max and must not satisfy the precondition", n, max+1)
		}
	}
	faults.clear()
}

// The demo counts f from its own fault registry, which is the only place the
// operator's intent is recorded.
func TestInjectedFaultsAreWhatGetCounted(t *testing.T) {
	cases := []struct {
		injected int
		want     int
	}{
		{0, 0},
		{1, 1},
		{3, 3},
		{4, 4},
	}
	for _, c := range cases {
		node := newCluster(5, c.injected)
		if got := node.faultCount(); got != c.want {
			t.Errorf("f=%v injected: faultCount() = %v, want %v", c.injected, got, c.want)
		}
	}
	faults.clear()
}

// The CA is excluded from N and from the honest set: f_max = N - 2 is derived
// with it honest and available (QBC_JSAC.tex L382).
func TestTheCAIsNeverOneOfTheCountedParticipants(t *testing.T) {
	node := fiveCluster()

	if node.IsBackup(node.GetCAID()) {
		t.Errorf("the CA must not count as a backup lieutenant")
	}
	if got := node.participantCount(); got != 5 {
		t.Errorf("participantCount() = %v, want N = 5 user nodes", got)
	}
	if got := node.honestBackupCount(); got != 4 {
		t.Errorf("honestBackupCount() = %v, want the 4 backups, not 5 with the CA", got)
	}
}

// Clearing has to be complete: a fault left over from an earlier run would make
// an honest round look faulty, which is the one thing the demo cannot afford.
func TestClearingFaultsLeavesNothingArmed(t *testing.T) {
	node := newCluster(5, 0)
	faults.set(0, FaultEquivocate)
	faults.set(2, FaultTamper)

	if got := node.faultCount(); got != 2 {
		t.Fatalf("faultCount() = %v, want 2", got)
	}

	faults.clear()
	if got := node.faultCount(); got != 0 {
		t.Errorf("after clear, faultCount() = %v, want 0", got)
	}
	if got := node.honestBackupCount(); got != 4 {
		t.Errorf("after clear, honestBackupCount() = %v, want all 4 backups", got)
	}
	for id := 0; id <= 5; id++ {
		if faults.isInjected(message.Identify(id)) {
			t.Errorf("node %v still armed after clear", id)
		}
	}
	if !node.premiseHolds() {
		t.Errorf("an all honest cluster must satisfy the precondition")
	}
}
