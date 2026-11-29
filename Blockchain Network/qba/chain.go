package qba

import (
	"fmt"
	"github.com/hyperledger/fabric/orderer/consensus"
	"github.com/hyperledger/fabric/orderer/consensus/qba/cmd"
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"github.com/hyperledger/fabric/orderer/consensus/qba/node"
	cb "github.com/hyperledger/fabric/protos/common"
	"time"
)

type Chain struct {
	exitChan    chan struct{}
	support     consensus.ConsenterSupport
	pbftNode	*node.Node
}

func NewChain(support consensus.ConsenterSupport) *Chain {
// create the circular-QBA consensus instance
	logger.Info("NewChain - ", support.ChainID())
	if node.GNode == nil {
		node.GNode = node.NewNode(cmd.ReadConfig(), support)
		node.GNode.Run()
	} else {
		node.GNode.RegisterChain(support)
	}

	c := &Chain{
		exitChan: make(chan struct{}),
		support:  support,
		pbftNode: node.GNode,
	}
	return c
}

// start the consensus goroutines
func (ch *Chain) Start() {
	logger.Info("start")
}

// report an error to the consensus subsystem
func (ch *Chain) Errored() <-chan struct{} {
	return ch.exitChan
}

// release resources
func (ch *Chain) Halt() {
	logger.Info("halt")
	select {
	case <- ch.exitChan:
	default:
		close(ch.exitChan)
	}
}

// before an Order of type Configure
func (ch *Chain) WaitReady() error {
	logger.Info("wait ready")
	return nil
}

// accept the transaction
func (ch *Chain) Order(env *cb.Envelope, configSeq uint64) error {
	logger.Info("Normal")
	select {
	case <-ch.exitChan:
		logger.Info("[CHAIN error exit normal]")
		return fmt.Errorf("Exiting")
	default:

	}
	req := &message.Request{
		Op:        message.Operation{
			Envelope:  env,
			ChannelID: ch.support.ChainID(),
			ConfigSeq: configSeq,
			Type:      message.TYPENORMAL,
		},
		TimeStamp: message.TimeStamp(time.Now().UnixNano()),
		ID:        0,
	}
	ch.pbftNode.SendPrimary(req)
	return nil
}

// receive configuration
func (ch *Chain) Configure(config *cb.Envelope, configSeq uint64) error {
	logger.Info("Config")
	select {
	case <-ch.exitChan:
		logger.Info("[CHAIN error exit config]")
		return fmt.Errorf("Exiting")
	default:
	}
	req := &message.Request{
		Op:        message.Operation{
			Envelope:  config,
			ChannelID: ch.support.ChainID(),
			ConfigSeq: configSeq,
			Type:      message.TYPECONFIG,
		},
		TimeStamp: message.TimeStamp(time.Now().UnixNano()),
		ID:        0,
	}
	ch.pbftNode.SendPrimary(req)
	return nil
}
