package node

import (
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/server"
	"log"
)

func (n *Node) QBAForwardThread() {
    for {
        select {
            case msg := <-n.QBAMessageRecv:
            //---------------------------------------------------------------------------------------------------------------------------------------------------
            //the label to define current broadcast phase
            //the label to output
            var BroadCastNotify string
            //determine broadcast phase by sender ID in received message
            //if sender ID is the ID of primary node,then current broadcast phase is phase I
            if msg.SenderID == n.GetPrimary() {
                BroadCastNotify="[BroadCast Phase]"
            }
            //if sender ID isn't the ID of primary node,then current broadcast phase is phase II
            if msg.SenderID != n.GetPrimary() {
                BroadCastNotify="[Circular Collection Phase]"
            }
            //---------------------------------------------------------------------------------------------------------------------------------------------------
            
            //main process
            if n.id!=message.Identify(len(n.table)-1){
                //fetch QDS private key of forwarder
                kx, ky, kz := n.Forwarder_KeyCache.CalculateKeyLines(n.ConsensusCount, msg.QdsNum,n.Forwarder_KeyCache.N)
                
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
                
                n.QBAKey_X = n.Forwarder_KeyCache.ReadKeyFromCache(kx)
                n.QBAKey_Y = n.Forwarder_KeyCache.ReadKeyFromCache(ky)
                n.QBAKey_Z = n.Forwarder_KeyCache.ReadKeyFromCache(kz)
            
                // A tampering lieutenant alters the order it forwards, keeping a
                // signature that can no longer verify. The CA is the verifier of
                // every QDS in the semi-centralised protocol, so it rejects this
                // segment (manuscript L382, protocol_description FIG.21).
                forwardDigest := msg.Digest
                tampered := false
                if n.tamperOncePerBatch() && n.IsBackup(n.id) {
                    forwardDigest = n.tamperedDigest(msg.Digest)
                    tampered = true
                }

                //pack the forward message to forward
                content1, msg1, err1 := message.NewQBAForwardMessage(forwardDigest,n.id,msg.SenderID,msg.QDSSignature,n.QBAKey_X,n.QBAKey_Y,n.QBAKey_Z,msg.QdsNum)
            
                //pack error check
                if err1 != nil {
                    log.Printf(BroadCastNotify+"generate QBA forward message error")
                    return
                }
            
                //forward message to RELIABLE NODE:pre-set node 4 be reliable node
                TargetID:=message.Identify(len(n.table)-1)
            
                //log:receive message from signer node
                log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v,forward:%v,verifier:%v]Receive QBA Message From Node %v",n.id,msg.SenderID,n.id,TargetID,msg.SenderID)
            
                //output check:node forwarder fetch the QDS private key of forwarder
                // QDS key material is not logged: all three shares in one log
                // file would allow anyone to forge a QDS signature.
                log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v,forward:%v,verifier:%v]forwarder node %v fetched its QDS key triple (suppressed)",n.id,n.CircleNodeIndex_Backward(),n.id,TargetID,n.id)
                if tampered {
                    trace.add(traceEntry{
                        Time:timeNowString(), Round:n.ConsensusCount, Attempt:n.roundAttempt(),
                        Node:n.id, Phase:BroadCastNotify, Signer:msg.SenderID, Forwarder:n.id,
                        Verifier:TargetID, QDSNum:msg.QdsNum, Event:"tamper_forward",
                        Reason:"injected tampering backup",
                        ValueTag:n.tagOf(forwardDigest),
                    })
                }
                //send the QBA forward message to chosen node
                go SendPost(content1,n.table[TargetID]+server.QBAForwardEntry)
            
                //log:forwarder node forward message to verifier node
                log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v,forward:%v,verifier:%v]Forward QBA Message To Node %v",n.id,msg.SenderID,n.id,TargetID,TargetID)      
            
                if msg.SenderID == n.GetPrimary() {
                    n.QBAMainMessage=n.QBAMainMessage[:0]
                    n.QBAMainMessage=append(n.QBAMainMessage,*msg)
                }
                //if sender ID isn't the ID of primary node,then current broadcast phase is phase II
                if msg.SenderID != n.GetPrimary() {
                    n.QBAMessageBackup=append(n.QBAMessageBackup,*msg1)
                }
            }
            
            //verify node just backup transaction data
            //to write block when consensus succeed
            if n.id==message.Identify(len(n.table)-1){
                n.QBAMainMessage=n.QBAMainMessage[:0]
                n.QBAMainMessage=append(n.QBAMainMessage,*msg)
                //use commit resule to pack the commit message to send back to forwarder node
                content2, _, err2 := message.NewQBACommitMessage(msg.Digest,n.id,msg.SenderID,n.QBAKey_X,n.QBAKey_Y,n.QBAKey_Z,"finish backup transaction data",msg.QdsNum)
             
                //pack error check
                if err2 != nil {
                    log.Printf(BroadCastNotify+"generate qba-commit message error")
                    return
                }
                //log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v]finish backup transaction data",n.id,msg.SenderID)
                go SendPost(content2,n.table[msg.SenderID]+server.QBACommitEntry)
            }
        }
    }
}


//func (n *Node) checkPrepareMsg(msg *message.Prepare) bool {
//	if n.view != msg.View {
//		return false
//	}
//	if !n.sequence.CheckBound(msg.Sequence) {
//		return false
//	}
//	return true
//}
