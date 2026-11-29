package message

import (
	"bytes"
	"testing"
)

// The CA's ability to answer "sigma*_3 is invalid" (protocol_description.pdf
// FIG.21) is the whole reason the semi-centralised protocol tolerates Byzantine
// lieutenants: a forged value is caught by a signature check rather than by a
// vote. That check is QDSVerify, and nothing in the tree pinned it, so every
// demonstration of a caught forgery rested on an untested function.
//
// What the theory needs of the scheme:
//
//   * the signing key is split between the forwarder and the verifier, so neither
//     party alone holds it, and the verifier restores it from its own share plus
//     the one travelling with the signature;
//   * a signature over the message a lieutenant actually gathered verifies, so an
//     honest gathering round is never blocked;
//   * a signature over any other message does not verify, which is what makes a
//     tampered segment visible;
//   * the message is a bit string, one bit per byte, which is why the demo can
//     render a value as 0101... and why the injected faults flip bits.

// bitString builds a share-shaped value: KeyLength bits, one per byte, from a
// seed. Real shares come from the offline key distribution; a test only needs
// values in the same format, since the scheme is linear over GF(2).
func bitString(seed byte) []byte {
	out := make([]byte, KeyLength)
	for i := range out {
		out[i] = (seed >> uint(i%8)) & 1
	}
	return out
}

// plus2 is the GF(2) addition the scheme uses to split and to restore a share.
func plus2(a, b []byte) []byte {
	out := make([]byte, KeyLength)
	for i := range out {
		out[i] = (a[i] + b[i]) % 2
	}
	return out
}

// triple is one party's X/Y/Z share of a signing key.
type triple struct{ x, y, z []byte }

// keySplit is one signing key divided between the forwarder and the verifier: for
// each of the three shares, forwarder + verifier = signer. QDSVerify restores the
// key exactly that way (Xr/Yr/Zr), which is why neither party can sign alone.
type keySplit struct {
	signer    triple
	forwarder triple
	verifier  triple
}

func newKeySplit() keySplit {
	keys := keySplit{
		signer:    triple{bitString(0x2d), bitString(0x6e), bitString(0xb7)},
		forwarder: triple{bitString(0x51), bitString(0x1c), bitString(0x9e)},
	}
	// The verifier holds whatever completes the split, share by share.
	keys.verifier = triple{
		x: plus2(keys.signer.x, keys.forwarder.x),
		y: plus2(keys.signer.y, keys.forwarder.y),
		z: plus2(keys.signer.z, keys.forwarder.z),
	}
	return keys
}

// gatheredMessage is a message of the length the scheme hashes, with a pattern a
// single bit flip demonstrably changes.
func gatheredMessage() []byte {
	out := make([]byte, MessageLength)
	for i := range out {
		out[i] = byte(i / 8 % 2)
	}
	return out
}

// sign runs the signer endpoint: the signer holds only its own triple.
func sign(keys keySplit, message, polynomial []byte) QDSSignature {
	return Sign(message, polynomial, keys.signer.x, keys.signer.y, keys.signer.z)
}

// verify runs the CA endpoint, which restores the signing key from the share
// travelling with the signature and the verifier's own share.
func verify(keys keySplit, message []byte, signature QDSSignature) string {
	return QDSVerify(message, signature,
		keys.forwarder.x, keys.forwarder.y, keys.forwarder.z,
		keys.verifier.x, keys.verifier.y, keys.verifier.z)
}

// The verifier can only judge a signature if it can restore the key that produced
// it, and neither party may hold that key on its own.
func TestTheVerifierRestoresTheSigningKey(t *testing.T) {
	keys := newKeySplit()

	shares := []struct {
		name                        string
		forwarder, verifier, signer []byte
	}{
		{"X", keys.forwarder.x, keys.verifier.x, keys.signer.x},
		{"Y", keys.forwarder.y, keys.verifier.y, keys.signer.y},
		{"Z", keys.forwarder.z, keys.verifier.z, keys.signer.z},
	}
	for _, share := range shares {
		if restored := plus2(share.forwarder, share.verifier); !bytes.Equal(restored, share.signer) {
			t.Errorf("share %v: forwarder + verifier does not restore the signer share", share.name)
		}
		if bytes.Equal(share.forwarder, share.signer) || bytes.Equal(share.verifier, share.signer) {
			t.Errorf("share %v: one party holds the whole key, so the split proves nothing", share.name)
		}
	}
}

// A signature over the message actually gathered must verify: an honest gathering
// round has to complete, and the fault tolerance claimed in the manuscript counts
// on the CA never blocking honest traffic.
func TestAGenuineSignatureVerifies(t *testing.T) {
	keys := newKeySplit()
	gathered, polynomial := gatheredMessage(), bitString(0x37)

	if got := verify(keys, gathered, sign(keys, gathered, polynomial)); got != "verify succeed" {
		t.Errorf("a genuine signature verified as %q, want \"verify succeed\": an honest round would be blocked", got)
	}
}

// FIG.21 in one assertion: a lieutenant forwards m* in place of m, and the
// signature that travelled with the packet no longer fits it. A single flipped bit
// is enough, which is why the injected fault flips bits rather than whole bytes.
// The signature is made over the honest message and then shown against a
// substitute: signing the forged value and checking that would prove nothing, which
// is exactly the mistake this test had to be written to avoid.
func TestASignatureOverAnAlteredMessageDoesNotVerify(t *testing.T) {
	keys := newKeySplit()
	gathered, polynomial := gatheredMessage(), bitString(0x37)

	honest := sign(keys, gathered, polynomial)
	if got := verify(keys, gathered, honest); got != "verify succeed" {
		t.Fatalf("baseline broken: %v", got)
	}

	for _, position := range []int{0, 1, 17, MessageLength / 2, MessageLength - 1} {
		forged := append([]byte{}, gathered...)
		forged[position] ^= 1
		if got := verify(keys, forged, honest); got != "verify failed" {
			t.Errorf("flipping bit %v verified as %q, want \"verify failed\": the CA would miss a forgery",
				position, got)
		}
	}
}

// A lieutenant cannot reuse or bend a signature either: altering either half of a
// valid signature has to break the check, otherwise a forged message could travel
// with a signature copied from an honest round.
func TestAnAlteredSignatureDoesNotVerify(t *testing.T) {
	keys := newKeySplit()
	gathered, polynomial := gatheredMessage(), bitString(0x37)

	signature := Sign(gathered, polynomial, keys.signer.x, keys.signer.y, keys.signer.z)

	for _, name := range []string{"hash string", "factor string"} {
		altered := QDSSignature{
			Digest: append([]byte{}, signature.Digest...),
			Factor: append([]byte{}, signature.Factor...),
		}
		if name == "hash string" {
			altered.Digest[0] ^= 1
		} else {
			altered.Factor[0] ^= 1
		}
		got := QDSVerify(gathered, altered,
			keys.forwarder.x, keys.forwarder.y, keys.forwarder.z,
			keys.verifier.x, keys.verifier.y, keys.verifier.z)
		if got != "verify failed" {
			t.Errorf("altering the %v verified as %q, want \"verify failed\"", name, got)
		}
	}
}

// The value on the wire is a bit string, one bit per byte: that is what the demo
// renders as 0101..., what the ring slices at a fixed stride, and what the two
// injected faults operate on. A value outside that format would be rejected for the
// wrong reason, since the theory has the CA reject a signature, never a malformed
// message.
func TestDigestExpandsToABitString(t *testing.T) {
	first, err := Digest(Message{Requests: []*Request{{ID: 1, TimeStamp: 7}}})
	if err != nil {
		t.Fatalf("Digest failed: %v", err)
	}
	second, err := Digest(Message{Requests: []*Request{{ID: 2, TimeStamp: 9}}})
	if err != nil {
		t.Fatalf("Digest failed: %v", err)
	}

	for name, value := range map[string][]byte{"first": first, "second": second} {
		if len(value) != MessageLength {
			t.Fatalf("%s digest is %v bytes, want the fixed MessageLength %v: the ring reads it at a fixed stride",
				name, len(value), MessageLength)
		}
		for i, b := range value {
			if b != 0 && b != 1 {
				t.Fatalf("%s digest byte %v is %v, want a single bit", name, i, b)
			}
		}
	}
	if bytes.Equal(first, second) {
		t.Errorf("two different batches digested to the same value, so the ring could not tell the orders apart")
	}
}
