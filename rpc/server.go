package rpc

import (
	"a/core"
	"fmt"
	"net/http"
)

type Server struct {
	addr string
	node *core.Node
}

func NewServer(cfg *core.Config, node *core.Node) *Server {
	return &Server{
		addr: fmt.Sprintf(":%d", cfg.RPCPort),
		node: node,
	}
}

func (s *Server) Start() {
	http.HandleFunc("/getBlock", s.GetBlockHandler)
	http.HandleFunc("/broadcastBlock", s.BroadcastBlockHandler)
	http.ListenAndServe(s.addr, nil)
}
