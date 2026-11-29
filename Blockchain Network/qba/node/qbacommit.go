package node

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/server"
	"log"
)

func (n *Node) QBACommitRecvThread() {
	for {
		select {
		case msg := <-n.QBACommitRecv:
			//n.buffer.BufferQBACommitMsg(msg)
			switch {

			//case I:
			//in BroadCast Phase,verifier node finish verify and send back to forwarder node
			//msg.SenderID == n.GetPrimary()-->Is Primary Node:no
			//msg.CommitType == "verify succeed" || msg.CommitType == "verify failed"-->Is Forwarder Node:yes
			case msg.SenderID == n.GetPrimary() && (msg.CommitType == "verify succeed" || msg.CommitType == "verify failed"): //case I
				n.handleBroadcastPhaseIVerify(msg)

			//case III
			//in Circular Collect Phase,verifier node finish verify and send back to forwarder node
			//msg.SenderID != n.GetPrimary()-->Is Primary Node:no
			//msg.CommitType == "verify succeed" || msg.CommitType == "verify failed"-->Is Forwarder Node:yes
			case msg.SenderID != n.GetPrimary() && (msg.CommitType == "verify succeed" || msg.CommitType == "verify failed"): //case I
				n.handleBroadcastPhaseIIVerify(msg)

			//case II:
			//in BroadCast Phase,forwarder node finish verify and notice main node to change node to be forwarder
			//msg.SenderID == n.GetPrimary()-->Is Primary Node:no
			//msg.CommitType == "verify succeed" || msg.CommitType == "verify failed"-->Is Forwarder Node:yes
			case msg.SenderID == n.GetPrimary() && msg.CommitType == "finished QDS" || msg.CommitType == "finish backup transaction data":
				n.handlePhaseIQDSFinish(msg)

			//case IV
			//in Circular Collect Phase,forwarder node finish verify and notice main node to change node to be signer
			case msg.SenderID != n.GetPrimary() && msg.CommitType == "finished QDS and circle all node forwarded":
				n.handlePhaseIIQDSFinish(msg)

			case msg.CommitType == "Ready To Check QDS Signature": //case infer
				n.handleSignCheckPrepare(msg)

			case msg.CommitType == "Check QDS Signature": //case execute
				n.handleSignCheck(msg)

			//The backups reached the default decision of sec. IV.A. That is an
			//answer like any other: the protocol requires every node to reply.
			//It just happens to order nothing.
			case msg.CommitType == CommitDecisionDefault: //case decision delta
				n.handleDecisionReceipt(msg)
			case msg.CommitType == "all signature valid": //case execute
				n.handleExecute(msg)
			}
		}
	}
}

func (n *Node) handleBroadcastPhaseIVerify(msg *message.QBACommitMessage) { //case I
	if len(n.QBAMainMessage) < 1 {
		// The master's message is indexed below. A commit message arriving
		// before this node has any round state must be ignored, not panic.
		log.Printf("[BroadCast Phase][cur_node:%v]no round state, ignore commit message", n.id)
		return
	}
	//forwarder also do a verify
	verifyresult := message.QDSVerify(msg.Digest, n.QBAMainMessage[0].QDSSignature, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, msg.QBAKey_X, msg.QBAKey_Y, msg.QBAKey_Z)

	//only if forwarder and verifier all successfully verify
	//then this QDS verify is successful
	//then node can proceed with subsequent operations
	if verifyresult == "verify succeed" && msg.CommitType == "verify succeed" {
		//notice main node
		//that this node has finished QDS
		content, _, err := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "finished QDS", msg.QdsNum)

		//package error check
		if err != nil {
			log.Printf("[BroadCast Phase]generate QBA commit message error")
			return
		}

		//send commit message to primary node
		go SendPost(content, n.table[msg.SenderID]+server.QBACommitEntry)

		//label:finished QDS
		log.Printf("[BroadCast Phase][cur_node:%v,signer:%v,forward:%v]Node %v finish QDS:%v", n.id, msg.SenderID, n.id, n.id, msg.QdsNum)
	}
	//case:verify failed
	//else{
	//}
}

func (n *Node) handleBroadcastPhaseIIVerify(msg *message.QBACommitMessage) { //case III
	if len(n.QBAMessageBackup) < 1 {
		log.Printf("[Circular Collection Phase][cur_node:%v]nothing forwarded, ignore commit message", n.id)
		return
	}
	if len(n.QBAMainMessage) < 1 {
		log.Printf("[Circular Collection Phase][cur_node:%v]no round state, ignore commit message", n.id)
		return
	}
	//forwarder also do a verify
	verifyresult := message.QDSVerify(msg.Digest[:len(msg.Digest)-message.KeyLength*2], n.QBAMessageBackup[len(n.QBAMessageBackup)-1].QDSSignature, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, msg.QBAKey_X, msg.QBAKey_Y, msg.QBAKey_Z)

	//only if forwarder and verifier all successfully verify
	//then this QDS verify is successful
	//then node can proceed with subsequent operations
	if verifyresult == "verify succeed" && msg.CommitType == "verify succeed" {

		//label:finished QDS
		log.Printf("[Circular Collection Phase][cur_node:%v,signer:%v,forward:%v]Node %v finish QDS:%v", n.id, msg.SenderID, n.id, n.id, msg.QdsNum)

		//choose the next node of circle
		TargetID := n.CircleNodeIndex()

		//case:finish this QDS,but not all node in circle has done QDS
		if n.id != msg.SenderID {
			//QDS counter add 1,mean that start next QDS
			qdsnum := msg.QdsNum + 1

			//fetch QDS private key of signer
			log.Printf("QDS time:%v", qdsnum)
			kx, ky, kz := n.Forwarder_KeyCache.CalculateKeyLines(n.ConsensusCount, qdsnum, n.Signer_KeyCache.N)
			n.QBAKey_X = n.Signer_KeyCache.ReadKeyFromCache(kx)
			n.QBAKey_Y = n.Signer_KeyCache.ReadKeyFromCache(ky)
			n.QBAKey_Z = n.Signer_KeyCache.ReadKeyFromCache(kz)

			//fetch irreducible polynomial factor
			factor := n.ReadNodeKey("/QBAKey/irreducible_coefficients.txt", (qdsnum-1)%20000+1, true)

			//combine message
			//format:prev_message-prev_sign-message_N-sign_N
			tmpmessage := msg.Digest
			tmpmessage = n.CombineMessage(tmpmessage, n.QBAMainMessage[0].Digest)
			tmpmessage = n.CombineMessage(tmpmessage, n.QBAMainMessage[0].QDSSignature.Digest)
			tmpmessage = n.CombineMessage(tmpmessage, n.QBAMainMessage[0].QDSSignature.Factor)

			//get QDS signature
			sig := message.Sign(tmpmessage, factor, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z)
			tmpmessage = n.CombineMessage(tmpmessage, sig.Digest)
			tmpmessage = n.CombineMessage(tmpmessage, sig.Factor)

			//output check:node signer fetch the QDS private key of signer
			n.logKeyTriple("[Circular Collection Phase]signer")

			//pack new QBA message
			//use the pre-saved QBA message to pack new QBA message
			SendQBAMessage := message.QBAMessage{
				Digest:   tmpmessage,
				SenderID: msg.SenderID,
				QDSSignature: message.QDSSignature{
					Digest: sig.Digest,
					Factor: sig.Factor,
				},
				Message: n.QBAMainMessage[0].Message,
				QdsNum:  qdsnum,
			}
			content, err := json.Marshal(SendQBAMessage)

			//pack error check
			if err != nil {
				log.Printf("[Circular Collection Phase]generate QBA forward message error")
				return
			}

			//send QBA message
			go SendPost(content, n.table[TargetID]+server.QBAMessageEntry)
			log.Printf("[Circular Collection Phase][cur_node:%v,signer:%v,forward:%v]Send QBA Message to Node %v", n.id, msg.SenderID, n.id, TargetID)

			//clean previous QBA message.
			// The length guard is not redundant with the one at the top of the
			// function: when a round is aborted, the watchdog of round.go clears
			// this slice from another goroutine, and popping unconditionally then
			// panics with "slice bounds out of range" and kills the orderer
			// process. A reset has already discarded the round, so there is
			// nothing left to pop and skipping the step is the correct outcome.
			if len(n.QBAMessageBackup) > 0 {
				n.QBAMessageBackup = n.QBAMessageBackup[:len(n.QBAMessageBackup)-1]
			}
		} else { //case:finish this QDS,but not all node in circle has done QDS
			//package commit message
			//notice primary node that all node in circle has done QDS
			content, _, err := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "finished QDS and circle all node forwarded", msg.QdsNum)

			//package error check
			if err != nil {
				log.Printf("[Circular Collection Phase]generate QBA commit message error")
				return
			}

			//send commit message to sender
			go SendPost(content, n.table[n.GetPrimary()]+server.QBACommitEntry)

			//log:finish this circle send
			log.Printf("[Circular Collection Phase][cur_node:%v,signer:%v,forward:%v]Node %v finish this circle QDS", n.id, msg.SenderID, n.id, n.id)
		}
	}
	//case:verify failed
	//else{
	//}
}

func (n *Node) handlePhaseIQDSFinish(msg *message.QBACommitMessage) { //case II
	//the process of case II is the primary node's procession
	if n.id != n.GetPrimary() {
		return
	}

	//save the commit message
	//mean that this node has performed forwarder node
	n.buffer.BufferQBACommitMsg(msg)

	//TargetID-->choose optional node to perform the new forwarder
	//FinishCheck-->and identify whether all optional node has performed forwarder
	TargetID, FinishCheck := n.FindTargetID(msg.SenderID)
	var qdsnum int
	//case:finish this QDS,and for this forwarder node,all optional node has performed verifier node
	//but not all optional node has performed forwarder node
	if !FinishCheck {
		//QDS counter add 1,mean that start next QDS
		if TargetID != message.Identify(len(n.table)-1) {
			qdsnum = msg.QdsNum + 1
			log.Printf("QDS time:%v", qdsnum)

			//fetch QDS private key of signer
			kx, ky, kz := n.Forwarder_KeyCache.CalculateKeyLines(n.ConsensusCount, qdsnum, n.Signer_KeyCache.N)
			n.QBAKey_X = n.Signer_KeyCache.ReadKeyFromCache(kx)
			n.QBAKey_Y = n.Signer_KeyCache.ReadKeyFromCache(ky)
			n.QBAKey_Z = n.Signer_KeyCache.ReadKeyFromCache(kz)

			//fetch irreducible polynomial factor
			factor := n.ReadNodeKey("/QBAKey/irreducible_coefficients.txt", qdsnum, true)

			// An equivocating master signs a different value for each backup
			// node. Every signature is genuine, so the CA validates all of them
			// and the honest backups gather an identical conflicting set.
			sendDigest := n.equivocatedDigest(n.equivocationBase(), TargetID)

			//get QDS signature
			sig := message.Sign(sendDigest, factor, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z)

			//output check:node signer fetch the QDS private key of signer
			n.logKeyTriple("[BroadCast Phase]signer")

			//use the pre-saved QBA message to pack new QBA message
			copy(n.QBAMainMessage[0].QDSSignature.Digest, sig.Digest)
			copy(n.QBAMainMessage[0].QDSSignature.Factor, sig.Factor)
			n.QBAMainMessage[0].QdsNum = qdsnum
		} else {
			qdsnum = msg.QdsNum
		}

		// Send a copy: under equivocation the outgoing digest differs from the
		// one the master keeps for itself.
		OutMessage := n.QBAMainMessage[0]
		if n.faultMode() == FaultEquivocate && n.IsBackup(TargetID) {
			OutMessage.Digest = n.equivocatedDigest(n.equivocationBase(), TargetID)
			trace.add(traceEntry{
				Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
				Node: n.id, Phase: "broadcast", Signer: n.id, Forwarder: TargetID,
				Verifier: n.GetCAID(), QDSNum: qdsnum, Event: "equivocate",
				Reason:   "master signed a distinct value for backup",
				ValueTag: n.tagOf(OutMessage.Digest),
			})
		}

		content, err := json.Marshal(OutMessage)
		//pack error check
		if err != nil {
			log.Printf("[BroadCast Phase]generate QBA forward message error")
			return
		}

		//send QBA message
		go SendPost(content, n.table[TargetID]+server.QBAMessageEntry)

		//log:send QBA message
		if TargetID != message.Identify(len(n.table)-1) {
			log.Printf("[BroadCast Phase][cur_node:%v,signer:%v,forward:%v]Send QBA Message to Node %v", n.id, msg.SenderID, n.id, TargetID)
		}

	} else { //case:finish this QDS,and all optional node has performed verifier node

		//log:finish broadcast I and start broadCast Phase II
		log.Printf("[BroadCast Phase]finished broadcast I")
		log.Printf("[BroadCast Phase]Start BroadCast Phase II")

		//use backup message to make new QBA message
		BackupMessage := n.buffer.QBACommitBuffer[message.Identify(len(n.table)-1)]

		//clear QBA commit message buffer to prepare for next phase
		n.buffer.ClearQBACommitMsg()
		n.buffer.BufferQBACommitMsg(BackupMessage)

		//choose an ID to notice it to send QBA message and start QDS
		TargetID, _ := n.FindTargetID(msg.ID)
		content, _, err := message.NewQBAPrepareMessage(n.id, msg.QdsNum)
		if err != nil {
			log.Printf("[BroadCast Phase]generate QBA prepare message error")
			return
		}
		go SendPost(content, n.table[TargetID]+server.QBAPrepareEntry)
		log.Printf("Notice Node %v to send QBA Message", TargetID)
	}
}

//case IV
func (n *Node) handlePhaseIIQDSFinish(msg *message.QBACommitMessage) {
	//the process of case II is the primary node's procession
	if n.id != n.GetPrimary() {
		return
	}
	if n.id == n.GetPrimary() {
		//save the message in QBA commit message buffer
		//mean that this node is already performed verifier
		//in subsequent QDS,when forwarder node choose node to forward message
		//then the node will avoid th forward message to this node
		n.buffer.BufferQBACommitMsg(msg)

		//TargetID-->choose optional node to perform the new forwarder
		//FinishCheck-->and identify whether all optional node has performed forwarder
		TargetID, FinishCheck := n.FindTargetID(n.id)

		//case:not all optional node has performed signer
		if !FinishCheck {
			//notice next node to send QBA message
			content, _, err := message.NewQBAPrepareMessage(n.id, msg.QdsNum)
			if err != nil {
				log.Printf("[Circular Collection Phase]generate QBA prepare message error")
				return
			}
			go SendPost(content, n.table[TargetID]+server.QBAPrepareEntry)
		} else {
			//notice all node to prepare for checking signature
			content1, _, err1 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "Ready To Check QDS Signature", msg.QdsNum)
			if err1 != nil {
				log.Printf("[Circular Collection Phase]generate QBA commit message error")
				return
			}
			for k, v := range n.table {
				if k == n.id || k == message.Identify(len(n.table)-1) {
					continue
				}
				go SendPost(content1, v+server.QBACommitEntry)
			}
			log.Printf("[Circular Collection Phase]Ready to check all signature")
			n.buffer.ClearQBACommitMsg()
		}
	}
}

func (n *Node) handleSignCheckPrepare(msg *message.QBACommitMessage) {
	if n.id != n.GetPrimary() {
		if len(n.QBAMessageBackup) < 1 {
			// No collected set yet. An unrequested or premature commit message
			// must not be able to crash the orderer.
			log.Printf("[Circular Collection Phase][cur_node:%v]no collected message to check, ignore", n.id)
			return
		}
		//combine message and signature
		//the message has containing all signature
		//send the signature to verifier node
		SavedMessage := n.CombineMessage(n.QBAMessageBackup[0].Digest, n.QBAMessageBackup[0].QDSSignature.Digest)
		content1, _, err1 := message.NewQBACommitMessage(SavedMessage, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "Check QDS Signature", msg.QdsNum)
		if err1 != nil {
			log.Printf("[Circular Collection Phase]generate QBA commit message error")
			return
		}
		go SendPost(content1, n.table[message.Identify(len(n.table)-1)]+server.QBACommitEntry)
	}
}

func (n *Node) handleSignCheck(msg *message.QBACommitMessage) {
	if n.id == message.Identify(len(n.table)-1) {
		n.buffer.BufferQBACommitMsg(msg)
		var commitresult string
		if len(n.buffer.QBACommitBuffer) == (len(n.table) - 2) {
			for k, v := range n.buffer.QBACommitBuffer {
				TmpMessage := v.Digest
				for i := 0; i < int((len(TmpMessage))/(message.MessageLength+message.KeyLength)); i++ {
					//in this message format
					//extract to signatures at a time
					sig_Digest1 := TmpMessage[i*(message.MessageLength+4*message.KeyLength)+message.MessageLength : i*(message.MessageLength+4*message.KeyLength)+message.MessageLength+2*message.KeyLength]
					sig_Digest2 := TmpMessage[i*(message.MessageLength+4*message.KeyLength)+message.MessageLength+2*message.KeyLength : i*(message.MessageLength+4*message.KeyLength)+message.MessageLength+4*message.KeyLength]
					verify_message1 := TmpMessage[i*(message.MessageLength+4*message.KeyLength) : i*(message.MessageLength+4*message.KeyLength)+message.MessageLength]
					verify_message2 := TmpMessage[:i*(message.MessageLength+4*message.KeyLength)+message.MessageLength+2*message.KeyLength]
					//ErrolLabel=false:sign not found
					ErrorLabel := make([]bool, 2)
					ErrorLabel[0] = false
					ErrorLabel[1] = false
					for _, savedQBAMsg := range n.QBAMessageBackup {
						//compare with the saved signature
						if bytes.Equal(savedQBAMsg.QDSSignature.Digest, sig_Digest1[:64]) && bytes.Equal(savedQBAMsg.QDSSignature.Factor, sig_Digest1[64:128]) {
							ErrorLabel[0] = true
							if ErrorLabel[0] == true {
								//fetch QDS private key of verifier
								kx, ky, kz := n.Verifier_KeyCache.CalculateKeyLines(n.ConsensusCount, savedQBAMsg.QdsNum, n.Verifier_KeyCache.N)
								tmp_QBAKey_X := n.Verifier_KeyCache.ReadKeyFromCache(kx)
								tmp_QBAKey_Y := n.Verifier_KeyCache.ReadKeyFromCache(ky)
								tmp_QBAKey_Z := n.Verifier_KeyCache.ReadKeyFromCache(kz)
								sig1 := message.QDSSignature{
									Digest: sig_Digest1[:message.KeyLength],
									Factor: sig_Digest1[message.KeyLength : 2*message.KeyLength],
								}
								//check the extracted signature
								commitresult = message.QDSVerify(verify_message1, sig1, savedQBAMsg.QBAKey_X, savedQBAMsg.QBAKey_Y, savedQBAMsg.QBAKey_Z, tmp_QBAKey_X, tmp_QBAKey_Y, tmp_QBAKey_Z)
								if commitresult == "verify failed" {
									//use commit resule to pack the commit message to send back to forwarder node
									content2, _, err2 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, commitresult, msg.QdsNum)

									//pack error check
									if err2 != nil {
										log.Printf("[Verify and Infer Phase]generate qba-commit message error")
										return
									}
									log.Printf("[Verify and Infer Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]Verify failed:invalid signature:%v", n.id, msg.SenderID, msg.ID, n.id, sig_Digest1)
									go SendPost(content2, n.table[k]+server.QBACommitEntry)
									return
								}
							}
						}
						if bytes.Equal(savedQBAMsg.QDSSignature.Digest, sig_Digest2[:64]) && bytes.Equal(savedQBAMsg.QDSSignature.Factor, sig_Digest2[64:128]) {
							//skip auxiliary binary sequence
							ErrorLabel[1] = true
							if ErrorLabel[1] == true {
								//fetch QDS private key of verifier
								kx, ky, kz := n.Verifier_KeyCache.CalculateKeyLines(n.ConsensusCount, savedQBAMsg.QdsNum, n.Verifier_KeyCache.N)
								tmp_QBAKey_X := n.Verifier_KeyCache.ReadKeyFromCache(kx)
								tmp_QBAKey_Y := n.Verifier_KeyCache.ReadKeyFromCache(ky)
								tmp_QBAKey_Z := n.Verifier_KeyCache.ReadKeyFromCache(kz)
								sig2 := message.QDSSignature{
									Digest: sig_Digest2[:message.KeyLength],
									Factor: sig_Digest2[message.KeyLength : 2*message.KeyLength],
								}
								tmpcommitresult := message.QDSVerify(verify_message2, sig2, savedQBAMsg.QBAKey_X, savedQBAMsg.QBAKey_Y, savedQBAMsg.QBAKey_Z, tmp_QBAKey_X, tmp_QBAKey_Y, tmp_QBAKey_Z)
								if tmpcommitresult == "verify failed" {
									//use commit resule to pack the commit message to send back to forwarder node
									content2, _, err2 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, tmpcommitresult, msg.QdsNum)

									//pack error check
									if err2 != nil {
										log.Printf("[Verify and Infer Phase]generate qba-commit message error")
										return
									}
									log.Printf("[Verify and Infer Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]Verify failed:invalid signature:%v", n.id, msg.SenderID, msg.ID, n.id, sig_Digest2)
									go SendPost(content2, n.table[k]+server.QBACommitEntry)
									return
								}
							}
						}
					}
					//signature not found
					if ErrorLabel[0] == false {
						//use commit resule to pack the commit message to send back to forwarder node
						content2, _, err2 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "verify failed:signature not found", msg.QdsNum)

						//pack error check
						if err2 != nil {
							log.Printf("[Verify and Infer Phase]generate qba-commit message error")
							return
						}
						log.Printf("[Verify and Infer Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]Verify failed:sign not found:%v", n.id, msg.SenderID, msg.ID, n.id, sig_Digest1)
						go SendPost(content2, n.table[k]+server.QBACommitEntry)
						return
					}
					//signature not found
					if ErrorLabel[1] == false {
						//use commit resule to pack the commit message to send back to forwarder node
						content2, _, err2 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "verify failed:signature not found", msg.QdsNum)

						//pack error check
						if err2 != nil {
							log.Printf("[Verify and Infer Phase]generate qba-commit message error")
							return
						}
						log.Printf("[Verify and Infer Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]Verify failed:sign not found:%v", n.id, msg.SenderID, msg.ID, n.id, sig_Digest2)
						go SendPost(content2, n.table[k]+server.QBACommitEntry)
						return
					}
				}
			}
			for k, _ := range n.buffer.QBACommitBuffer {
				//use commit resule to pack the commit message to send back to forwarder node
				content2, _, err2 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "all signature valid", msg.QdsNum)

				//pack error check
				if err2 != nil {
					log.Printf("[Verify and Infer Phase]generate qba-commit message error")
					return
				}
				log.Printf("[Verify and Infer Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]all signature valid", n.id, msg.SenderID, msg.ID, n.id)
				go SendPost(content2, n.table[k]+server.QBACommitEntry)
			}
			n.buffer.ClearQBACommitMsg()
			n.QBAMessageBackup = n.QBAMessageBackup[:0]
		}
	}
}

func (n *Node) handleExecute(msg *message.QBACommitMessage) {
	// Backup nodes R1..R(N-1): evaluate the deterministic decision function D on
	// the message set F gathered during the circular collection phase.
	//
	// D replaces the previous test "at least half of the collected segments
	// equal the value the master sent to me". That test used a per-node
	// reference, so honest nodes holding an identical F could disagree (3-vs-1),
	// which contradicts the manuscript claim that "identical inputs will result
	// in the same output for all honest nodes" (L378). D depends on F only, and
	// F differs between honest backups at most by a cyclic rotation, so every
	// honest node now reaches the same conclusion.
	if n.IsBackup(n.id) {
		// The decision belongs to the window this node is evaluating. If the
		// master closes the round while D is being computed, the marker must not
		// be re-labelled as a decision of the next window.
		window := n.ConsensusCount
		if len(n.QBAMessageBackup) < 1 {
			// The CA verdict reached this node before it had gathered anything:
			// ignore it instead of indexing an empty slice.
			log.Printf("[Decision Phase][cur_node:%v]no gathered set F, ignore commit message", n.id)
			return
		}
		F := n.CollectF(n.QBAMessageBackup[0].Digest)
		// The input of D is defined as F^i = {m_1, ..., m_(N-1)}, one element per
		// lieutenant (MS L378), so a set with fewer elements is not that input and
		// must not be decided on. The danger of the shorter reading is not cosmetic:
		// a one element set is trivially unanimous, so an interrupted lap would
		// decide its single element, announce agreement and write a block the ring
		// never gathered, while the nodes holding the complete set decide something
		// else. That is a fork between honest nodes, which is the one thing this
		// protocol exists to prevent.
		//
		// Nothing is aborted or restarted here on purpose: the theory defines no
		// recovery for this case, so the round is simply left undecided and the
		// watchdog, an implementation detail already labelled as such, reaps it.
		if len(F) != n.expectedSegments() {
			trace.add(traceEntry{
				Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
				Node: n.id, Phase: "decision", Event: "F_incomplete",
				Reason: fmt.Sprintf("F holds %v of the %v elements MS L378 defines as the input of D: not decided",
					len(F), n.expectedSegments()),
			})
			log.Printf("[Decision Phase][cur_node:%v]F holds %v elements, want %v: not decided",
				n.id, len(F), n.expectedSegments())
			return
		}

		decision := n.Decide(F)
		tags := make([]string, 0, len(F))
		for _, seg := range F {
			tags = append(tags, n.tagOf(seg))
		}

		if decision == nil {
			// D(F) = the default output. The set F is conflicting, and per
			// protocol_description.pdf sec. IV.A every honest backup holds the
			// *same* conflicting set, so all of them reach the same decision:
			// there is no order to execute. That agreement is still a consensus,
			// not a failure, so it is answered and committed like any other
			// decision -- the QBA protocol requires every node to reply. The
			// block records delta with a marker envelope because delta has no
			// transaction, but the round must advance the ledger; otherwise the
			// demo would call a reached consensus "no decision".
			round.markDecided("delta")
			trace.add(traceEntry{
				Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
				Node: n.id, Phase: "decision", Event: "D=delta",
				Reason: "conflicting set F = {" + joinTags(tags) + "} -> every honest backup decides delta",
			})
			log.Printf("[Decision Phase][cur_node:%v]D(F) = delta, F={%v} -> consensus on no order", n.id, joinTags(tags))

			content, _, err := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, CommitDecisionDefault, msg.QdsNum)
			if err != nil {
				log.Printf("[Decision Phase][cur_node:%v]generate decision message error", n.id)
				return
			}
			n.writeDeltaBlock(window, "D(F)=delta: delta marker decision block appended, no transaction to execute")
			go SendPost(content, n.table[n.GetPrimary()]+server.QBACommitEntry)
			go SendPost(content, n.table[message.Identify(len(n.table)-1)]+server.QBACommitEntry)
			n.QBAMessageBackup = n.QBAMessageBackup[:0]
			return
		}

		trace.add(traceEntry{
			Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
			Node: n.id, Phase: "decision", Event: "D=m",
			Reason:   "all segments of F equal (" + n.tagOf(decision) + ")",
			ValueTag: n.tagOf(decision),
		})
		log.Printf("[Decision Phase][cur_node:%v]D(F) = %v, F={%v}", n.id, n.tagOf(decision), joinTags(tags))

		// Bind the value to the payload *before* answering, not before writing.
		//
		// The order is the substance. The commander writes a block because the honest
		// lieutenants answered that they agreed, so a lieutenant that answers first
		// and refuses afterwards hands the commander the unanimity of an honest round
		// while keeping its own ledger still: exactly the divergence this check was
		// added to prevent, moved one line earlier in the same function. An answer
		// that will not be honoured must not be sent at all.
		//
		// An honest round cannot trip this: the phase-I message stored here carries
		// the digest NewQBAMessage computed from the batch packed beside it, and the
		// circular collection never replaces it, because that branch only stores a
		// message whose sender is the commander.
		if !n.heldBatchMatchesSignedValue() {
			trace.add(traceEntry{
				Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
				Node: n.id, Phase: "decision", Event: "batch_not_signed",
				Reason: "the payload held does not hash to the signed value: neither answered nor written",
			})
			log.Printf("[Decision Phase][cur_node:%v]held batch does not match the signed digest, no answer sent", n.id)
			n.QBAMessageBackup = n.QBAMessageBackup[:0]
			return
		}

		content2, _, err2 := message.NewQBACommitMessage(msg.Digest, n.id, msg.SenderID, n.QBAKey_X, n.QBAKey_Y, n.QBAKey_Z, "all signature valid", msg.QdsNum)

		//pack error check
		if err2 != nil {
			log.Printf("[Verify and Infer Phase]generate qba-commit message error")
			return
		}
		log.Printf("[Verify and Infer Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]Consensus succeed", n.id, msg.SenderID, msg.ID, n.id)
		go SendPost(content2, n.table[n.GetPrimary()]+server.QBACommitEntry)
		go SendPost(content2, n.table[message.Identify(len(n.table)-1)]+server.QBACommitEntry)
		n.QBAMessageBackup = n.QBAMessageBackup[:0]
		// The answer is still sent so the master and the CA can see the ring
		// finish, but a backup may not append a block outside N > f+1. The
		// decision belongs to the boundary demonstration, not to the ledger.
		if !n.premiseHolds() {
			trace.add(traceEntry{
				Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
				Node: n.id, Phase: "commit", Event: "boundary_no_block",
				Reason: "D(F)=m outside N > f+1: no block written by a boundary backup",
			})
			return
		}
		n.buffer.AppendToExecuteQueue(&n.QBAMainMessage[0])
		n.executeNotify <- true
		return
	}

	// Primary and CA: write the block only after every backup node confirmed a
	// successful decision. Confirmations are counted per backup id and an id
	// outside the backup set is rejected, so a single faulty backup can no
	// longer forge the four confirmations needed to write a block.
	if n.id == n.GetPrimary() || n.id == n.GetCAID() {
		n.handleDecisionReceipt(msg)
	}
}

// handleDecisionReceipt is the master and CA side of the decision phase. A backup
// answers with either the order it decided or the default output of sec. IV.A, and
// both kinds are collected by the same rule: the round is decided once every
// honest backup has answered that way.
//
// The condition of sec. I.A is agreement among the *honest* lieutenants, so the
// tally credits the receipts of the backups the operator did not inject. A
// Byzantine backup still answers -- the protocol requires a reply from every
// node -- its answer is simply not evidence.
func (n *Node) handleDecisionReceipt(msg *message.QBACommitMessage) {
	if n.IsBackup(n.id) {
		// Backups decide; they do not tally the decision.
		return
	}
	if !n.IsBackup(msg.ID) {
		log.Printf("[Decision Phase][cur_node:%v]decision from %v is not a backup node, ignore", n.id, msg.ID)
		return
	}
	// The window this receipt belongs to. It is captured before the tally: a
	// close notice may advance ConsensusCount while the last receipt is being
	// counted, and the decision must not be re-labelled as one of the next
	// window.
	window := n.ConsensusCount
	// A receipt can only be evidence while this process still holds the message of
	// the round being decided. Once the round has closed, by a decision, by a
	// commit or by the watchdog, QBAMainMessage is emptied: there is no signed
	// batch left to execute, so the answers of that round have nothing to decide,
	// and the batch below would index an empty slice. An abandoned round whose
	// backups answered while it was closing reaches here by itself, because the
	// watchdog clears these buffers while those answers are still on the wire.
	//
	// The test is on the message, not on IsConsensusRunning: only the master ever
	// sets that flag, and the CA tallies here too, so a flag test would silently
	// switch the CA's half of the decision off.
	if len(n.QBAMainMessage) < 1 {
		log.Printf("[Decision Phase][cur_node:%v]no round message held, ignore decision from %v", n.id, msg.ID)
		return
	}
	n.buffer.BufferQBACommitMsg(msg)

	// Outside N > f+1 the mechanism has been run for demonstration only. Wait
	// until every backup has answered, then close the round without a block and
	// record why: there is no honest backup whose agreement could be evidence.
	if n.boundaryRound || !n.premiseHolds() {
		n.closeBoundaryRound()
		return
	}

	honest := n.honestBackupCount()
	if honest < 1 {
		return
	}
	if n.HonestReceiptCount(msg.CommitType) != honest {
		return
	}

	if msg.CommitType == CommitDecisionDefault {
		n.closeRoundOnDefaultDecision(window)
		return
	}

	log.Printf("[Decision Phase][cur_node:%v,signer:%v,forward:%v,verifier:%v]Consensus succeed", n.id, msg.SenderID, msg.ID, n.id)
	round.markDecided("m")
	// One round orders one batch. The receipts of a batch that has already been
	// queued must not queue it again, whether they arrive twice because a message
	// was delivered twice or because someone replayed them: the block of that batch
	// would be written a second time.
	if n.orderedWindow == n.ConsensusCount {
		trace.add(traceEntry{
			Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
			Node: n.id, Phase: "decision", Event: "already_ordered",
			Reason: "the batch of this key window was already queued: a receipt set is tallied at most once",
		})
		log.Printf("[Decision Phase][cur_node:%v]batch of window %v already ordered, ignore further receipts", n.id, n.ConsensusCount)
		return
	}
	// The same binding on the side that collects the receipts. Without it the
	// commander and the CA would queue whatever they happen to hold, on receipts
	// that attest a value neither has matched to that payload.
	if !n.heldBatchMatchesSignedValue() {
		trace.add(traceEntry{
			Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
			Node: n.id, Phase: "decision", Event: "batch_not_signed",
			Reason: "the payload held does not hash to the signed value: refusing to write a block the signatures do not cover",
		})
		log.Printf("[Decision Phase][cur_node:%v]held batch does not match the signed digest, no block written", n.id)
		return
	}
	n.orderedWindow = n.ConsensusCount
	n.buffer.AppendToExecuteQueue(&n.QBAMainMessage[0])
	n.executeNotify <- true
	n.buffer.ClearQBACommitMsg()
}

// closeBoundaryRound ends a demonstration round that ran below N > f+1. The
// ring and the CA verdicts are real, but the protocol makes no claim here, so
// the round is closed without a block as soon as every backup has answered.
// The event names the missing honest evidence instead of calling this a
// consensus failure.
func (n *Node) closeBoundaryRound() {
	expected := len(n.table) - 2
	if len(n.buffer.QBACommitBuffer) < expected {
		return
	}
	n.buffer.ClearQBACommitMsg()
	trace.add(traceEntry{
		Time: timeNowString(), Round: n.ConsensusCount, Attempt: n.roundAttempt(),
		Node: n.id, Phase: "decision", Event: "boundary_no_consensus",
		Reason: fmt.Sprintf("%v backup(s) answered, but only %v honest participant(s) remain: no honest lieutenant can satisfy sec. I.A; N-f<2, so no block is claimed",
			expected, n.participantCount()-n.faultCount()),
	})
	log.Printf("[Decision Phase][cur_node:%v]boundary round: %v backups answered, no honest agreement claim, no block", n.id, expected)
	if n.id != n.GetPrimary() {
		return
	}
	closed := n.ConsensusCount
	n.ConsensusCount++
	round.closeRound()
	n.boundaryRound = false
	n.broadcastRoundResetSync(n.ConsensusCount)
	n.resetConsensusState()
	trace.add(traceEntry{
		Time: timeNowString(), Round: closed, Attempt: 0,
		Node: n.id, Phase: "commit", Event: "advanced",
		Reason: "boundary round consumed one key row (implementation detail)",
	})
}

// closeRoundOnDefaultDecision ends a round that agreed on the default output.
// Every honest backup answered, and all of them answered the same way, so the
// round reached a consensus; what they agreed on is not an order, therefore the
// round commits a deterministic delta marker block rather than a chaincode
// transaction, and it closes in the attempt it took. It is not aborted and not
// restarted: sec. IV.A treats this as a decision, not a failure.
//
// Advancing the key window is an implementation detail, not a protocol step: the
// rows of this window were consumed by the delta round, and a one-time key row
// must never sign a second message, so the next batch starts one window later.
func (n *Node) closeRoundOnDefaultDecision(window int) {
	// Serialise the whole close with the master's reset. The tally may have
	// started while `window` was still open; without the lock the reset can move
	// ConsensusCount between that check and the marker write.
	n.roundCloseMu.Lock()
	if window != n.ConsensusCount {
		n.roundCloseMu.Unlock()
		log.Printf("[Decision Phase][cur_node:%v]default decision for window %v arrived after it closed; ignore",
			n.id, window)
		return
	}
	round.markDecided("delta")
	trace.add(traceEntry{
		Time: timeNowString(), Round: window, Attempt: n.roundAttempt(),
		Node: n.id, Phase: "decision", Event: "consensus_delta",
		Reason: "every honest backup decided delta: consensus reached, delta decision block committed",
	})
	log.Printf("[Decision Phase][cur_node:%v]honest backups all decided delta -> consensus, appending the delta decision block", n.id)
	n.writeDeltaBlock(window, "D(F)=delta: delta marker decision block appended after every honest backup agreed")
	n.buffer.ClearQBACommitMsg()

	if n.id != n.GetPrimary() {
		// Only the master owns the round and the key window.
		n.roundCloseMu.Unlock()
		return
	}
	// The window this round consumed, recorded before it moves on: every event the
	// round produced belongs to it, and the replay groups by that number.
	closed := window
	n.ConsensusCount++
	// closeRound, not resetBatch: the round decided something, and this batch
	// writes no block, so the decision has to survive until the next round starts
	// or the page would show a consensus of sec. IV.A as no decision at all.
	round.closeRound()
	n.roundCloseMu.Unlock()
	// Delivered synchronously: every orderer must leave the consumed key window
	// before the next round signs anything.
	// A delta round is the one close that appends a block. Tell every peer to
	// append its copy before the reset moves the key window: a CA that lost the
	// final decision receipt must not be left one block behind.
	n.broadcastRoundResetSync(n.ConsensusCount, true)
	n.resetConsensusState()
	trace.add(traceEntry{
		Time: timeNowString(), Round: closed, Attempt: 0,
		Node: n.id, Phase: "key window", Event: "advanced",
		Reason: "implementation detail: the rows of the closed window were consumed without writing a block",
	})
}
