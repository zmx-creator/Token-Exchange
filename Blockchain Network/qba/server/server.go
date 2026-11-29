package server

import (
	"github.com/hyperledger/fabric/orderer/consensus/qba/cmd"
	"github.com/hyperledger/fabric/orderer/consensus/qba/message"
	"log"
	"net/http"
	"strconv"
)

const (
	RequestEntry= "/request"
	QBAPrepareEntry= "/qbapreprepare"
	QBAMessageEntry= "/qbamessage"
	QBAForwardEntry= "/qbaforward"
	QBACommitEntry= "/qbacommit"
	QBAVoteEntry= "/qbavote"
)

// serve HTTP requests
type HttpServer struct {
	port   int
	server *http.Server
	requestRecv       chan *message.Request
	QBAPrepareRecv    chan *message.QBAPrepareMessage
	QBAMessageRecv    chan *message.QBAMessage
	QBAForwardRecv    chan *message.QBAForwardMessage
	QBACommitRecv     chan *message.QBACommitMessage
	QBAVoteRecv       chan *message.QBAVoteMessage
	// extraHandlers holds the demo admin endpoints (/status, /trace, /fault).
	// They are registered by the node package to avoid an import cycle.
	// extraHandlers holds the demo/admin endpoints, registered by the node
	// package to avoid an import cycle.
	extraHandlers map[string]func(http.ResponseWriter, *http.Request)
}

func NewServer(cfg *cmd.SharedConfig) *HttpServer {
	httpServer := &HttpServer{
		port:   cfg.Port,
		server: nil,
	}
	// set server
	return httpServer
}

// RegisterAdmin attaches the demonstration endpoints.
func (s *HttpServer) RegisterAdmin(h map[string]func(http.ResponseWriter, *http.Request)) {
	s.extraHandlers = h
}

// config server: to register the handle chan
func (s *HttpServer) RegisterChan(r    chan *message.Request,p chan *message.QBAPrepareMessage,m chan *message.QBAMessage,f chan *message.QBAForwardMessage, c chan *message.QBACommitMessage,v chan *message.QBAVoteMessage) {
	log.Printf("[Server] register the chan for listen func")
	s.requestRecv           = r
	s.QBAMessageRecv          = m
	s.QBAPrepareRecv          = p
	s.QBAForwardRecv   = f
	s.QBACommitRecv    = c
	s.QBAVoteRecv      = v
}

func (s *HttpServer) Run() {
	// register server service and run
	log.Printf("[Node] start the listen server")
	s.registerServer()
}

func (s *HttpServer) registerServer() {
	log.Printf("[Server] set listen port:%d\n", s.port)

	httpRegister := map[string]func(http.ResponseWriter, *http.Request){
		RequestEntry:    s.HttpRequest,
		QBAMessageEntry: s.QBAMessage,
		QBAPrepareEntry: s.QBAPrepare,
		QBAForwardEntry:    s.QBAForward,
		QBACommitEntry:     s.QBACommit,
		QBAVoteEntry: s.QBAVote,
	}

	mux := http.NewServeMux()
	for k, v := range httpRegister {
		log.Printf("[Server] register the func for %s", k)
		mux.HandleFunc(k, v)
	}

	for k, v := range s.extraHandlers {
		log.Printf("[Server] register the admin func for %s", k)
		mux.HandleFunc(k, v)
	}

	s.server = &http.Server{
		Addr:    ":" + strconv.Itoa(s.port),
		Handler: mux,
	}

	if err := s.server.ListenAndServe(); err != nil {
		log.Printf("[Server Error] %s", err)
		return
	}
}
