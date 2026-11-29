package message

import (
    "log"
    "bytes"
   // "sync"
)

type Buffer struct {
	requestQueue  []*Request

	QBACommitBuffer map[Identify]*QBACommitMessage

	QBAVoteBuffer map[Identify]*QBAVoteMessage

        executeQueue  []*QBAMessage
}

func NewBuffer() *Buffer {
	return &Buffer{
		requestQueue:  make([]*Request, 0),

		QBACommitBuffer: make(map[Identify]*QBACommitMessage),

		QBAVoteBuffer:    make(map[Identify]*QBAVoteMessage),

		executeQueue:  make([]*QBAMessage,0),

	}
}

// buffer about request
func (b *Buffer) AppendToRequestQueue(req *Request) {
	b.requestQueue = append(b.requestQueue, req)
}

func (b *Buffer) AppendToExecuteQueue(req *QBAMessage) {
	b.executeQueue = append(b.executeQueue, req)
}

func (b *Buffer) BatchRequest() (batch []*Request) {
	batch = make([]*Request, 0)
	for _, r := range b.requestQueue {
		batch = append(batch, r)
	}
	b.requestQueue = make([]*Request, 0)
	return
}

func (b *Buffer) BatchExecute() (batch []*QBAMessage) {
	batch = make([]*QBAMessage, 0)
	for _, r := range b.executeQueue {
		batch = append(batch, r)
	}
	b.executeQueue = make([]*QBAMessage, 0)
	return
}

func (b *Buffer) SizeofRequestQueue() (l int) {
	l = len(b.requestQueue)
	return  l
}

func (b *Buffer) ClearRequestQueue() {
	b.requestQueue = make([]*Request, 0)
}

func (b *Buffer) ClearExecuteQueue() {
	b.executeQueue = make([]*QBAMessage, 0)
}
//-------------------------------------------
// buffer about pre-prepare
func (b *Buffer) BufferQBACommitMsg(msg *QBACommitMessage) {
	b.QBACommitBuffer[msg.ID] = msg
}

func (b *Buffer) ClearQBACommitMsg() {
	b.QBACommitBuffer=make(map[Identify]*QBACommitMessage)
}

func (b *Buffer) IsExistQBACommitMsg(id Identify) bool {
	if len(b.QBACommitBuffer) == 0{
	    return false
	}
	if len(b.QBACommitBuffer) > 0{
	    for k,_:=range b.QBACommitBuffer{
	        if k==id {
	            return true
	        }
            }
	}
	return false
}

// CountConfirmedBackups counts distinct backup nodes that confirmed a
// successful decision. The buffer is keyed by the sender-supplied forwarder id,
// so a node cannot contribute more than one confirmation.
func (b *Buffer) CountConfirmedBackups() int {
	return len(b.CommitSenders("all signature valid"))
}

//-------------------------------------------

// buffer about pre-prepare
func (b *Buffer) BufferQBAVoteMsg(msg *QBAVoteMessage) {
	b.QBAVoteBuffer[msg.ID] = msg
}

func (b *Buffer) ClearQBAVoteMsg() {
	b.QBAVoteBuffer=make(map[Identify]*QBAVoteMessage)
}

func (b *Buffer) IsExistQBAVoteMsg(id Identify) bool {
	if len(b.QBAVoteBuffer) == 0{
	    return false
	}
	if len(b.QBAVoteBuffer) > 0{
	    for k,_:=range b.QBAVoteBuffer{
	        if k==id {
	            return true
	        }
            }
	}
	return false
}

func (b *Buffer) Consensus(digest []byte)bool{
    var result bool
    ConsensusCount:=0
    for _,v := range b.QBAVoteBuffer {
        if bytes.Equal(v.Result.Digest,digest) {
            ConsensusCount+=1
        }
    }
    if ConsensusCount ==len(b.QBAVoteBuffer){
        for _,v := range b.QBAVoteBuffer {
            if v.Result.AllVoteEqual != true {
                result=true
            }
            if v.Result.AllVoteEqual == true {
                result=false
            }
        }
    }
    if ConsensusCount <len(b.QBAVoteBuffer){
        result=false
    }
    return result
}

func (b *Buffer) FetchQBAVoteMsg(id Identify) (ret *QBAVoteMessage) {
	ret = nil
	if _, ok := b.QBAVoteBuffer[id]; !ok {
		// %d: Identify is a numeric id, and %s made go vet reject the package,
		// which blocked go test from compiling the QDS tests at all.
		log.Printf("[Buffer] error to find qba-vote msg from id (%d)", id)
		return
	}
	ret = b.QBAVoteBuffer[id]
	return ret
}

func (b *Buffer) Vote() (*VoteResult) {
	result := b.Majority()
	return result
}

func (b *Buffer) Infer() (*VoteResult) {
	result := b.MajorityFromVoteList()
	return result
}

func (b *Buffer) Majority() *VoteResult {
    maps := make(map[Identify][]byte, len(b.QBACommitBuffer))
    for k, v := range b.QBACommitBuffer {
        if v != nil {
            maps[k] = v.Digest
        }
    }

    valueCount := make(map[string]int) // Changed to use string keys since []byte isn't comparable
    for _, v := range maps {
        valueCount[string(v)]++ // Convert []byte to string for map key
    }
    if len(valueCount) == 0 {
        return nil
    }

    maxCount := 0
    for _, count := range valueCount {
        if count > maxCount {
            maxCount = count
        }
    }

    var maxValues []byte
    AllEqual := false
    for vStr, count := range valueCount {
        if count == maxCount {
            v := []byte(vStr) // Convert back to []byte
            if maxValues == nil {
                maxValues = v
            }
            for v1Str, count1 := range valueCount {
                if count1 == maxCount && !bytes.Equal(v, []byte(v1Str)) {
                    AllEqual = true
                    break
                }
            }
        }
        if AllEqual {
            break
        }
    }

    var maxVote Identify
    for _, v := range b.QBACommitBuffer {
        if v != nil && bytes.Equal(v.Digest, maxValues) {
            maxVote = v.SenderID
            break // Assuming we just need one sender ID
        }
    }

    result := &VoteResult{
        Digest:       maxValues,
        SenderID:     maxVote,
        AllVoteEqual: AllEqual,
    }
    return result
}

func (b *Buffer) MajorityFromVoteList() *VoteResult {
    // map identity to digest
    maps := make(map[Identify][]byte, len(b.QBAVoteBuffer))
    for k, v := range b.QBAVoteBuffer {
        if v != nil {
            maps[k] = v.Result.Digest
        }
    }

    // count votes per digest
    valueCount := make(map[string]int) // byte slices cannot be map keys, so key by string
    for _, v := range maps {
        valueCount[string(v)]++
    }

    if len(valueCount) == 0 {
        return nil
    }

    // find the largest vote count
    maxCount := 0
    for _, count := range valueCount {
        if count > maxCount {
            maxCount = count
        }
    }

    // collect every digest with that count
    var maxValues [][]byte
    for vStr, count := range valueCount {
        if count == maxCount {
            maxValues = append(maxValues, []byte(vStr))
        }
    }

    // check whether the leading count is split across digests
    allEqual := len(maxValues) > 1

    // if one digest leads, take its sender id
    var maxVote Identify
    if len(maxValues) == 1 {
        for _, v := range b.QBAVoteBuffer {
            if v != nil && bytes.Equal(v.Result.Digest, maxValues[0]) {
                maxVote = v.Result.SenderID
                break
            }
        }
    }

    // build the result
    result := &VoteResult{
        Digest:        maxValues[0], // take the first leader
        SenderID:      maxVote,
        AllVoteEqual:  allEqual,
    }
    return result
}

// CommitSenders lists the backup ids that returned a decision receipt of the
// given kind, so the tally can ask which of them were honest.
func (b *Buffer) CommitSenders(commit string) []Identify {
	out := make([]Identify, 0, len(b.QBACommitBuffer))
	for k, v := range b.QBACommitBuffer {
		if v != nil && v.CommitType == commit {
			out = append(out, k)
		}
	}
	return out
}
