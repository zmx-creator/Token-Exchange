package node

import (
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/server"
	"log"
)

func (n *Node) QBAVerifyAndCommitThread() {
    for {
        select {
            case msg := <-n.QBAForwardRecv:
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
            
            n.QBAMessageBackup=append(n.QBAMessageBackup,*msg)
            var TmpMessage []byte
            
            if msg.SenderID == n.GetPrimary() {
                TmpMessage=n.CombineMessage(TmpMessage,msg.Digest)
            }
            //if sender ID isn't the ID of primary node,then current broadcast phase is phase II
            if msg.SenderID != n.GetPrimary() {
                TmpMessage=n.CombineMessage(TmpMessage,msg.Digest[:len(msg.Digest)-message.KeyLength*2])
            }
            
            //log:verifier node received message from forwarder node
            log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v,forward:%v,verifier:%v]Receive Forward Message From Node %v",n.id,msg.SenderID,msg.ID,n.id,msg.ID)
            
            //fetch QDS private key of verifier
            kx, ky, kz := n.Verifier_KeyCache.CalculateKeyLines(n.ConsensusCount, msg.QdsNum,n.Verifier_KeyCache.N)
            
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
            
            n.QBAKey_X = n.Verifier_KeyCache.ReadKeyFromCache(kx)
            n.QBAKey_Y = n.Verifier_KeyCache.ReadKeyFromCache(ky)
            n.QBAKey_Z = n.Verifier_KeyCache.ReadKeyFromCache(kz)
            
            //output check:node forwarder fetch the QDS private key of verifier
            // The verifier key pair is not logged. Together with the signer and
            // forwarder shares it would allow anyone reading the log to forge a
            // QDS signature.
            log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v,forward:%v,verifier:%v]verifier node %v fetched its QDS key triple (suppressed)",n.id,msg.SenderID,msg.ID,n.id,n.id)
            
            //get the verify result
            commitresult :=message.QDSVerify(TmpMessage,msg.QDSSignature,msg.QBAKey_X,msg.QBAKey_Y,msg.QBAKey_Z,n.QBAKey_X,n.QBAKey_Y,n.QBAKey_Z)
            
            // The CA is the verifier of every QDS in the semi-centralised
            // protocol: record its per-segment verdict and the reason, so the
            // demo page can show which signature an injected node broke.
            n.traceVerdict(BroadCastNotify,commitresult,verifyReason(commitresult),msg.SenderID,msg.ID,n.id,msg.QdsNum,n.verifiedSegment(msg))

            //use commit resule to pack the commit message to send back to forwarder node
            content1, _, err1 := message.NewQBACommitMessage(msg.Digest,n.id,msg.SenderID,n.QBAKey_X,n.QBAKey_Y,n.QBAKey_Z,commitresult,msg.QdsNum)
            
            //pack error check
            if err1 != nil {
                log.Printf(BroadCastNotify+"generate qba-commit message error")
                return
            }
            
            //send message back to forwarder node
            go SendPost(content1,n.table[msg.ID]+server.QBACommitEntry)
            
            //log:send message back to forwarder node
            log.Printf(BroadCastNotify+"[cur_node:%v,signer:%v,forward:%v,verifier:%v]Finish Verify And Send Back To Node %v",n.id,msg.SenderID,msg.ID,n.id,msg.ID)
        }
    }
}

