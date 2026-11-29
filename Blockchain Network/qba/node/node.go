package node

import (
	"github.com/hyperledger/fabric/orderer/consensus"
	"github.com/hyperledger/fabric/orderer/consensus/qba/cmd"
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/server"
	"log"
	"sync"
)

var GNode *Node = nil

type Node struct {
	cfg    *cmd.SharedConfig
	server *server.HttpServer

	id       message.Identify
	table    map[message.Identify]string
	faultNum uint

	buffer *message.Buffer

	IsQBAConsensusRunning bool

	QBAMainMessage   []message.QBAMessage
	QBAMessageBackup []message.QBAForwardMessage
	ConsensusCount   int
	// roundBaseDigest is the master's own order digest for the open round.
	// Per-recipient equivocation is derived from this stable base so two
	// recipients can never be handed the same value by accident.
	roundBaseDigest []byte
	// roundSendContent keeps the exact bytes the master sent to start the open
	// round, so a restart retransmits them instead of signing a new digest with
	// the same QDS key rows.
	roundSendContent []byte
	// orderedWindow is the key window whose batch this process has already queued
	// for execution. ConsensusCount is the batch identifier every node agrees on
	// (faultinject.go uses it the same way), so it says whether the receipts being
	// tallied belong to a batch that has already been ordered once. Without it a
	// second, identical set of receipts re-queues the same batch and writes a second
	// block: one round must produce one block.
	//
	// The alternative of clearing QBAMainMessage after queueing is not safe: the
	// execute queue holds a pointer into that slice's backing array, and the next
	// round's phase-I branch truncates the slice to zero length and appends over
	// index 0 again, which would rewrite the batch still waiting to be executed.
	orderedWindow int
	// deltaWindow is the key window for which this process has already appended
	// the marker decision block of a default (delta) decision. Delta is a
	// consensus output, not a failed round: every honest participant writes the
	// same marker block once, so a duplicate receipt or a repeated local decision
	// cannot append a second block for the same round.
	deltaWindow int
	// deltaMu guards the check-and-append of deltaWindow. A delta round closes
	// through two paths at the CA: the last decision receipt and the master's
	// close notice. They can arrive at the same instant, and both would pass the
	// deltaWindow test before either set it, appending two marker blocks and
	// leaving the CA one block ahead of every other orderer.
	deltaMu sync.Mutex
	// roundCloseMu serialises closing a delta window with the master's reset.
	// Without it a receipt that passed the "round still open" test can finish
	// its tally after the reset has moved ConsensusCount, and its marker block
	// then lands in the next window.
	roundCloseMu sync.Mutex
	// boundaryRound marks a round opened outside N > f+1 for the demonstration.
	// The mechanism runs so the ring and the CA verdicts are visible, but no
	// block and no consensus may be claimed for it.
	boundaryRound bool

	QBAKey_X []byte
	QBAKey_Y []byte
	QBAKey_Z []byte

	IsConsensusRunning bool

	Signer_KeyCache    KeyCache
	Forwarder_KeyCache KeyCache
	Verifier_KeyCache  KeyCache

	requestRecv    chan *message.Request
	QBAPrepareRecv chan *message.QBAPrepareMessage
	QBAMessageRecv chan *message.QBAMessage
	QBAForwardRecv chan *message.QBAForwardMessage
	QBACommitRecv  chan *message.QBACommitMessage
	QBAVoteRecv    chan *message.QBAVoteMessage

	QBAMessageSendNotify chan bool
	executeNotify        chan bool

	supports map[string]consensus.ConsenterSupport
}

func NewNode(cfg *cmd.SharedConfig, support consensus.ConsenterSupport) *Node {
	node := &Node{
		// config
		cfg: cfg,
		// http server
		server: server.NewServer(cfg),
		// information about node
		id:       cfg.Id,
		table:    cfg.Table,
		faultNum: cfg.FaultNum,
		// the message buffer to store msg
		buffer:             message.NewBuffer(),
		ConsensusCount:     1,
		QBAKey_X:           make([]byte, message.KeyLength),
		QBAKey_Y:           make([]byte, message.KeyLength),
		QBAKey_Z:           make([]byte, message.KeyLength),
		IsConsensusRunning: false,
		Signer_KeyCache: KeyCache{
			cacheData:  make([][]byte, 3*KeyCacheWindowLength*(len(cfg.Table)*(len(cfg.Table)-3)+2)),
			cacheStart: 1,
			cacheEnd:   3 * KeyCacheWindowLength * (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			filename:   "/QBAKey/key_signer.txt",
			W:          3 * KeyCacheWindowLength * (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			N:          (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			W0:         KeyCacheWindowLength,
			totalLines: 500000,
		},
		Forwarder_KeyCache: KeyCache{
			cacheData:  make([][]byte, 3*KeyCacheWindowLength*(len(cfg.Table)*(len(cfg.Table)-3)+2)),
			cacheStart: 1,
			cacheEnd:   3 * KeyCacheWindowLength * (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			filename:   "/QBAKey/key_forwarder.txt",
			W:          3 * KeyCacheWindowLength * (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			N:          (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			W0:         KeyCacheWindowLength,
			totalLines: 500000,
		},
		Verifier_KeyCache: KeyCache{
			cacheData:  make([][]byte, 3*KeyCacheWindowLength*(len(cfg.Table)*(len(cfg.Table)-3)+2)),
			cacheStart: 1,
			cacheEnd:   3 * KeyCacheWindowLength * (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			filename:   "/QBAKey/key_verifier.txt",
			W:          3 * KeyCacheWindowLength * (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			N:          (len(cfg.Table)*(len(cfg.Table)-3) + 2),
			W0:         KeyCacheWindowLength,
			totalLines: 500000,
		},

		//QBANodeList:make([]message.Identify,0),
		QBAMainMessage:   make([]message.QBAMessage, 0),
		QBAMessageBackup: make([]message.QBAForwardMessage, 0),
		requestRecv:      make(chan *message.Request),
		QBAPrepareRecv:   make(chan *message.QBAPrepareMessage),
		QBAMessageRecv:   make(chan *message.QBAMessage),
		QBAForwardRecv:   make(chan *message.QBAForwardMessage),
		QBACommitRecv:    make(chan *message.QBACommitMessage),
		QBAVoteRecv:      make(chan *message.QBAVoteMessage),
		// chan for notify pre-prepare send thread
		QBAMessageSendNotify: make(chan bool),
		// chan for notify execute op and reply thread
		executeNotify: make(chan bool),
		supports:      make(map[string]consensus.ConsenterSupport),
	}
	log.Printf("[Node] the node id:%d, fault number:%d\n", node.id, node.faultNum)
	node.RegisterChain(support)
	return node
}

func (n *Node) RegisterChain(support consensus.ConsenterSupport) {
	if _, ok := n.supports[support.ChainID()]; ok {
		return
	}
	log.Printf("[Node] Register the chain(%s)", support.ChainID())
	n.supports[support.ChainID()] = support
}

func (n *Node) Run() {
	// first register chan for server
	n.server.RegisterChan(n.requestRecv, n.QBAPrepareRecv, n.QBAMessageRecv, n.QBAForwardRecv, n.QBACommitRecv, n.QBAVoteRecv)
	// demonstration, fault-injection and round-reset endpoints
	n.server.RegisterAdmin(n.adminHandlers())
	go n.server.Run()
	go n.requestRecvThread()
	go n.QBAMessageSendOneThread()
	go n.QBAForwardThread()
	go n.QBAVerifyAndCommitThread()
	go n.QBACommitRecvThread()
	go n.QBAMessageSendTwoThread()
	go n.executeAndReplyThread()
	go n.RoundWatchdog()
}
