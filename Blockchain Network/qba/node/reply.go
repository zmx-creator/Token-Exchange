package node

import (
	"fmt"
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	cb "github.com/hyperledger/fabric/protos/common"
	protoutils "github.com/hyperledger/fabric/protos/utils"
	"log"
)

var test_reqeust_num uint64 = 0

// deltaDecisionChannel is the channel whose request produced the conflicting
// set. The default output is not a transaction, but it is still a ledger
// decision and must be committed on that channel. Using a request's channel
// avoids hard-coding the demo channel name and keeps the decision block on the
// same ledger as the batch that was being ordered.
func (n *Node) deltaDecisionChannel() string {
	if len(n.QBAMainMessage) == 0 {
		return ""
	}
	for _, req := range n.QBAMainMessage[0].Message.Requests {
		if req != nil && req.Op.ChannelID != "" {
			return req.Op.ChannelID
		}
	}
	return ""
}

// deltaDecisionEnvelope is the marker carried by a delta decision block. A
// Fabric block must contain at least one envelope carrying a channel header;
// without it peers cannot even determine the channel ("block is empty"). The
// marker is deliberately not a chaincode invocation: delta has no order to
// execute. It makes the consensus result deliverable while the transaction
// validator marks the marker non-executable.
func (n *Node) deltaDecisionEnvelope(channel string, window int) *cb.Envelope {
	chdr := &cb.ChannelHeader{
		Type:      int32(cb.HeaderType_ENDORSER_TRANSACTION),
		ChannelId: channel,
		// The marker must be byte-identical on every orderer. Including the
		// local node id here would make each orderer write a different block
		// hash for the same delta decision, which is a ledger fork even though
		// every node would report the same height.
		TxId: fmt.Sprintf("delta-%d", window),
	}
	payload := &cb.Payload{
		Header: &cb.Header{ChannelHeader: protoutils.MarshalOrPanic(chdr)},
	}
	return &cb.Envelope{Payload: protoutils.MarshalOrPanic(payload)}
}

// writeDeltaBlock appends the deterministic delta decision block for the key
// window named by `window`. Delta is a consensus result, so its block must
// advance the ledger exactly like an order decision; it carries a
// channel-header marker instead of a chaincode invocation because the
// conflicting set has no order to execute. The guard makes the operation
// idempotent for one key window.
//
// The window is a parameter rather than read from ConsensusCount: a decision
// can finish after the master's close notice has advanced the counter, and the
// block still belongs to the window that was decided. A stale window is
// ignored; the close notice has already appended that block (or the round was
// outside the premise, where no block may be claimed).
func (n *Node) writeDeltaBlock(window int, reason string) bool {
	if !n.premiseHolds() {
		trace.add(traceEntry{
			Time: timeNowString(), Round: window, Attempt: n.roundAttempt(),
			Node: n.id, Phase: "commit", Event: "boundary_no_block",
			Reason: "delta outside N > f+1: the protocol makes no claim, so no block is written",
		})
		return false
	}
	channel := n.deltaDecisionChannel()
	if channel == "" && len(n.supports) == 1 {
		// A close notice can arrive after the round buffers were cleared. This
		// demo registers one channel, so its name is unambiguous and the marker
		// still lands on the same ledger.
		for only := range n.supports {
			channel = only
		}
	}
	if channel == "" {
		log.Printf("[Decision Phase][cur_node:%v]delta decided but no channel is available; no block appended", n.id)
		return false
	}
	support, ok := n.supports[channel]
	if !ok {
		log.Printf("[Decision Phase][cur_node:%v]delta decided but channel %v is not registered; no block appended", n.id, channel)
		return false
	}

	// Check-and-append is one critical section: the last decision receipt and
	// the master's close notice may both call this for the same window.
	n.deltaMu.Lock()
	defer n.deltaMu.Unlock()
	if window != n.ConsensusCount {
		log.Printf("[Decision Phase][cur_node:%v]delta decision for window %v arrived after it closed (now %v); no block appended",
			n.id, window, n.ConsensusCount)
		return false
	}
	if n.deltaWindow == window {
		return false
	}
	n.deltaWindow = window
	block := support.CreateNextBlock([]*cb.Envelope{n.deltaDecisionEnvelope(channel, window)})
	support.WriteBlock(block, nil)
	trace.add(traceEntry{
		Time: timeNowString(), Round: window, Attempt: n.roundAttempt(),
		Node: n.id, Phase: "commit", Event: "block_written",
		Reason: reason,
	})
	log.Printf("[Decision Phase][cur_node:%v]delta block appended on %v", n.id, channel)
	return true
}

func (n *Node) executeAndReplyThread() {
	for {
		select {
		case <-n.executeNotify:
			// execute batch
			batchs := n.buffer.BatchExecute()
			if len(batchs) == 0 {
				log.Printf("[Reply] lost sequence now")
				continue
			}
			requestBatchs := make([]*message.Request, 0)
			for _, b := range batchs {
				requestBatchs = append(requestBatchs, b.Message.Requests...)
			}
			// map the digest to request
			test_reqeust_num = test_reqeust_num + uint64(len(requestBatchs))
			log.Printf("[Reply]execute request(%d)", test_reqeust_num)
			// pending state
			pending := make(map[string]bool)
			for _, r := range requestBatchs {
				msg := r.Op.Envelope
				channel := r.Op.ChannelID
				configSeq := r.Op.ConfigSeq
				switch r.Op.Type {
				case message.TYPECONFIG:
					var err error
					seq := n.supports[channel].Sequence()
					if configSeq < seq {
						if msg, _, err = n.supports[r.Op.ChannelID].ProcessConfigMsg(r.Op.Envelope); err != nil {
							log.Println(err)
						}
					}
					batch := n.supports[channel].BlockCutter().Cut()
					if batch != nil {
						block := n.supports[channel].CreateNextBlock(batch)
						n.supports[channel].WriteBlock(block, nil)
					}
					pending[channel] = false
					// write config block
					block := n.supports[channel].CreateNextBlock([]*cb.Envelope{msg})
					log.Printf("Create Block Number:%v", block.Header.Number)
					n.supports[channel].WriteConfigBlock(block, nil)
				case message.TYPENORMAL:
					seq := n.supports[channel].Sequence()
					if configSeq < seq {
						if _, err := n.supports[channel].ProcessNormalMsg(msg); err != nil {
						}
					}
					batches, p := n.supports[channel].BlockCutter().Ordered(msg)
					for _, batch := range batches {
						block := n.supports[channel].CreateNextBlock(batch)
						log.Printf("Create Block Number:%v", block.Header.Number)
						n.supports[channel].WriteBlock(block, nil)
					}
					pending[channel] = p
				}
			}
			for k, v := range pending {
				if v {
					batch := n.supports[k].BlockCutter().Cut()
					if batch != nil {
						block := n.supports[k].CreateNextBlock(batch)
						log.Printf("Create Block Number:%v", block.Header.Number)
						n.supports[k].WriteBlock(block, nil)
					}
				}
			}
			log.Printf("Finish Write Block")
			n.ConsensusCount++
			// Release the round. Only the running flag and the master-side
			// scratch state are cleared here: the execute queue still holds
			// pointers into QBAMainMessage, so those buffers are left alone.
			n.IsConsensusRunning = false
			n.roundSendContent = nil
			n.roundBaseDigest = nil
			round.resetBatch()
			// The block belongs to the key window that just decided, not to the
			// one ConsensusCount now names, so the demo timeline can group the
			// commit with the verdicts and the decision of that same round.
			trace.add(traceEntry{
				Time: timeNowString(), Round: n.ConsensusCount - 1, Attempt: 0,
				Node: n.id, Phase: "commit", Event: "block_written",
				Reason: "D(F)=m, block appended",
			})
		}
	}
}
