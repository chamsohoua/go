package network

import (
	"a/core"
	block "a/module"
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p-core/peer"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
)

type Network struct {
	host    host.Host
	authSet *core.AuthoritySet
	peers   map[string]peer.ID
	mu      sync.Mutex
	Node    *core.Node
}

func NewNetwork(cfg *core.Config, authSet *core.AuthoritySet) *Network {
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/4001"),
	)
	core.CheckError(err)
	return &Network{
		host:    h,
		authSet: authSet,
		peers:   make(map[string]peer.ID),
	}
}

func (n *Network) Start() {
	n.host.SetStreamHandler("/poa/1.0.0", n.handleStream)
	fmt.Println("Node started with PeerID:", n.host.ID().String())
}

func (n *Network) ConnectBootstrapPeers(bootstrapPeers []string) {
	for _, addr := range bootstrapPeers {
		info, err := peer.AddrInfoFromString(addr)
		if err == nil {
			err = n.host.Connect(context.Background(), *info)
			if err == nil {
				fmt.Println("Connected to bootstrap peer:", addr)
				n.mu.Lock()
				n.peers[info.ID.String()] = info.ID
				n.mu.Unlock()
			}
		}
	}
}

func (n *Network) handleStream(s network.Stream) {
	dec := json.NewDecoder(s)
	var msg Message
	if err := dec.Decode(&msg); err == nil {
		if msg.Type == BlockMsgType {
			var block block.Block
			if err := json.Unmarshal(msg.Data, &block); err == nil {
				n.Node.HandleBlock(&block)
			}
		}
	}
	s.Close()
}

func (n *Network) Broadcast(block *block.Block) {
	msg := Message{
		Type: BlockMsgType,
		Data: mustJson(block),
	}
	payload := mustJson(msg)
	n.mu.Lock()
	for _, pid := range n.peers {
		stream, err := n.host.NewStream(context.Background(), pid, "/poa/1.0.0")
		if err == nil {
			stream.Write(payload)
			stream.Close()
		}
	}
	n.mu.Unlock()
}

func mustJson(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
