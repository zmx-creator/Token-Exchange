package node

import (
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/server"
	"log"
	"encoding/json"
	"time"
)

// send pre-prepare thread by request notify or timer
func (n *Node) QBAMessageSendOneThread() {
    // TODO change timer duration from config
    duration := time.Second
    timer := time.After(duration)
    for {
        select {
            // recv request or time out
            case <-n.QBAMessageSendNotify:
            if n.id == n.GetPrimary(){
                n.QBAMessageSendOneHandleFunc()
            }
            case <-timer:
            timer = nil
            if n.id == n.GetPrimary(){
                n.QBAMessageSendOneHandleFunc()
            }
            timer = time.After(duration)
        }
    } 
}

func (n *Node) QBAMessageSendOneHandleFunc(){
    if n.id == n.GetPrimary(){
        //determine whether the transaction queue is empty
	if n.buffer.SizeofRequestQueue() < 1 {
		return
	}
	
	//The fault-tolerance statement is derived under N > f+1, i.e. at least two
	//honest participants excluding the CA (QBC_JSAC.tex L382). Below that the
	//protocol makes no claim at all. The demonstration still runs the mechanism
	//once so the broadcast, the ring and the CA verdicts can be seen, but the
	//decision path is marked as outside the guarantee and writes no block.
	boundary := !n.premiseHolds()
	if boundary {
		notePremiseFailure(n)
	} else {
		premiseReported = -1
	}
	//determine whether consensus is running
	//only when consensus is not running,this consensus can be started
	if !n.IsConsensusRunning {
	    n.IsConsensusRunning=true
	    n.boundaryRound=boundary
	}else if n.IsConsensusRunning {
		return
	}
	
	// batch request to discard network traffic
	batch := n.buffer.BatchRequest()
	if len(batch) < 1 {
		return
	}
	log.Printf("Start Consensus:%v",n.ConsensusCount)

	// Align every other orderer on this key window before a single byte of the
	// round is signed. The window number selects the QDS key row the CA verifies
	// against, and each node advances it on its own as soon as it has written the
	// block, so the master can be a window ahead of a CA that is still catching
	// up. The first segment of the new round would then be checked against the
	// keys of the previous window and reported as altered after signing, which
	// would look like the CA catching a forgery that never happened. Ordering the
	// window synchronously costs one round trip per round, on a round that
	// already spends seconds gathering.
	n.broadcastRoundResetSync(n.ConsensusCount)
	
	QDSNum:=1
	
	// use QDS Count to read different QDS private key
	//QDSNum := (len(n.table)*((len(n.table)-3))+2)*(n.ConsensusCount-1)+1
	
	//label:Start QDS:QDS time
	log.Printf("QDS time:%v",QDSNum)
	
	//fetch QDS private key of signer
	kx, ky, kz := n.Signer_KeyCache.CalculateKeyLines(n.ConsensusCount, QDSNum,n.Signer_KeyCache.N)
	
	//if the key cache is insufficient,the keys will be read from file
	//first clear the currend key cache
	if kx>n.Signer_KeyCache.cacheEnd {
	    n.Signer_KeyCache.cacheData=make([][]byte,3*KeyCacheWindowLength*(len(n.table)*(len(n.table)-3)+2)) 
	}
	if kx>n.Forwarder_KeyCache.cacheEnd {
	    n.Forwarder_KeyCache.cacheData=make([][]byte,3*KeyCacheWindowLength*(len(n.table)*(len(n.table)-3)+2)) 
	}
	if kx>n.Verifier_KeyCache.cacheEnd {
	    n.Verifier_KeyCache.cacheData=make([][]byte,3*KeyCacheWindowLength*(len(n.table)*(len(n.table)-3)+2)) 
	}
	
	//then read key from file into the cache
	if len(n.Signer_KeyCache.cacheData[0])==0{
	    result:=n.Signer_KeyCache.LoadCacheForLine(kx)
	    if result==false{
	        log.Printf("read file error")
	        return
	    }
	}
	if len(n.Forwarder_KeyCache.cacheData[0])==0{
	    result:=n.Forwarder_KeyCache.LoadCacheForLine(kx)
	    if result==false{
	        log.Printf("read file error")
	        return
	    }
	}
	if len(n.Verifier_KeyCache.cacheData[0])==0{
	    result:=n.Verifier_KeyCache.LoadCacheForLine(kx)
	    if result==false{
	        log.Printf("read file error")
	        return
	    }
	}
	n.QBAKey_X = n.Signer_KeyCache.ReadKeyFromCache(kx)
	n.QBAKey_Y = n.Signer_KeyCache.ReadKeyFromCache(ky)
	n.QBAKey_Z = n.Signer_KeyCache.ReadKeyFromCache(kz)
	
	//test message
	//testmessage := []byte{1, 0, 0, 1, 1, 0, 1, 1, 0, 1, 1, 0, 1, 1, 1, 0, 0, 1, 0, 1, 1, 0, 0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 1, 0, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 0, 1, 0, 1, 1, 0, 0, 1, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0, 1, 0, 0, 1, 0, 0, 1, 1, 1, 1, 1, 0, 0, 1, 0, 1, 1, 1, 0, 1, 0, 0, 1, 1, 1, 1, 1, 0, 1, 1, 1, 0, 0, 1, 1, 0, 1, 1, 0, 1, 1, 1}
        
	//fetch irreducible polynomial factor
	factor := n.ReadNodeKey("/QBAKey/irreducible_coefficients.txt",(QDSNum-1)%20000+1 ,true)
	
	//use message digest to send in QBA broadcast round
	//Digest need to convert to byte array and modify to a proper length which is smaller than const 'MessageLength'
	transaction := message.Message{Requests:batch}
	messageDigest,_ := message.Digest(transaction)

	// Remember the master's own order for this round. Per-recipient
	// equivocation is always derived from this stable base.
	n.roundBaseDigest = messageDigest
	log.Printf("Check:Key Length:%v",len(n.QBAKey_X))
	log.Printf("Check:Key Length:%v",len(n.QBAKey_Y))
	log.Printf("Check:Key Length:%v",len(n.QBAKey_Z))
	
	// Open a round: attempt counter, deadline and the retry budget live in
	// round.go. The master is the only node that starts rounds.
	attempt := round.startRound()

	// An equivocating master signs a different value for the first backup node.
	// The value actually sent may differ from the one the master keeps.
	sendDigest := n.equivocatedDigest(messageDigest,message.Identify(1))

	//get QDS signature
	sig := message.Sign(sendDigest,factor,n.QBAKey_X,n.QBAKey_Y,n.QBAKey_Z)
	
	//log:Start BroadCast Phase I
        log.Printf("[BroadCast Phase]Start BroadCast Phase")
        
	//packing the QBA Message to Send in QBA broadcast round
        content, msg, _, err := message.NewQBAMessage(n.id,batch,sig,QDSNum)  
                
        //pack error check
        if err != nil {
            log.Printf("[BroadCast Phast I]generate New QBA message error")
            return
        }
        
        trace.add(traceEntry{
            Time:timeNowString(), Round:n.ConsensusCount, Attempt:attempt,
            Node:n.id, Phase:"broadcast", Signer:n.id, Forwarder:message.Identify(1),
            Verifier:n.GetCAID(), QDSNum:QDSNum, Event:"start_round",
            Reason:"master broadcasts to backup 1", ValueTag:n.tagOf(sendDigest),
        })

        //output check:node signer fetch the QDS private key of signer
        // The QDS private keys and the polynomial factor are deliberately not
        // printed: leaking all three shares lets anyone forge a QDS signature.
        log.Printf("[BroadCast Phase][cur_node:%v,signer:%v,forward:%v]signer node %v fetched its QDS key triple (suppressed)",n.id,n.id,message.Identify(1),n.id)
        
        //output check:node primary send QBA Message to start QBA broadcast round
        log.Printf("[BroadCast Phase][cur_node:%v,signer:%v,forward:%v]Send QBA Message To Node %v",n.id,n.id,message.Identify(1),message.Identify(1))
        
        //send QBA Message
        // The content produced above carries the digest recomputed from the
        // batch, so it does not match sendDigest when the master equivocates.
        // That would hand the recipient an honest message together with a
        // signature over a different value, which the CA reports as a forgery.
        // An equivocating master is not forging in that sense: the protocol has
        // it sign a distinct, genuine message per backup node, every signature
        // verifies, and safety is then provided by the decision function D
        // instead of by the CA (protocol_description.pdf sec. IV, FIG.3).
        // So the value that was signed is the value that goes on the wire.
        sendContent := content
        if n.faultMode() == FaultEquivocate {
            OutMessage := *msg
            OutMessage.Digest = sendDigest
            if encoded, encErr := json.Marshal(OutMessage); encErr == nil {
                sendContent = encoded
            }
        }

        go SendPost(sendContent, n.table[message.Identify(1)] + server.QBAMessageEntry)
        
        // Keep the exact bytes of this round so an abort+restart retransmits
        // them instead of signing a new digest with the same QDS key rows.
        n.roundSendContent = sendContent

        //save the QBA Message which already send,to perpare for next send
        //clear the saved QBA message that may be the QBA message which saved in last QBA Consensus
        n.QBAMainMessage=make([]message.QBAMessage,0)
        
        //saved QBA Message
        n.QBAMainMessage=append(n.QBAMainMessage,*msg)
    }	
}



