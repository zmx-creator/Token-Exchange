package message

import (
	"bytes"
	"encoding/json"
	"testing"

	cb "github.com/hyperledger/fabric/protos/common"
)

// A receiver can only bind a signed digest to the payload it holds if recomputing
// the digest gives the same answer on both sides of the wire. The digest is defined
// over the JSON encoding of the batch, and a batch carries a Fabric Envelope, so the
// question is empirical: does an Envelope survive marshal -> unmarshal -> marshal
// byte for byte? If it does not, a check built on the recomputation would reject
// honest rounds, which is worse than the gap it closes.
func TestDigestSurvivesTheWireEncoding(t *testing.T) {
	batch := Message{Requests: []*Request{
		{
			TimeStamp: 1234,
			ID:        7,
			// The Envelope is a generated protobuf type, which is exactly why this is
			// worth measuring: its JSON form is not the wire form the orderer built the
			// digest from, and it carries XXX_ bookkeeping fields alongside.
			Op: Operation{
				Envelope:  &cb.Envelope{Payload: []byte{1, 2, 3, 250}, Signature: []byte{9, 8, 7}},
				ChannelID: "mychannel",
				ConfigSeq: 3,
				Type:      TYPENORMAL,
			},
		},
		{TimeStamp: 1235, ID: 8, Op: Operation{ChannelID: "mychannel", Type: TYPENORMAL}},
		{TimeStamp: 1236, ID: 9}, // the fields left at their zero values on purpose
	}}

	before, err := Digest(batch)
	if err != nil {
		t.Fatalf("digest failed: %v", err)
	}

	encoded, err := json.Marshal(batch)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var received Message
	if err := json.Unmarshal(encoded, &received); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	after, err := Digest(received)
	if err != nil {
		t.Fatalf("digest of the received batch failed: %v", err)
	}

	if !bytes.Equal(before, after) {
		t.Errorf("the digest of a batch changed across one wire encoding, so a receiver cannot bind a signed digest to a payload")
	}
}
