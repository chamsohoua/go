package broadcast

import (
	block "a/module"
	"a/network"
)

type Broadcaster struct {
	net *network.Network
}

func NewBroadcaster(net *network.Network) *Broadcaster {
	return &Broadcaster{net: net}
}

func (b *Broadcaster) Start() {
	// No loop needed, broadcasting is event-driven in this design
}

func (b *Broadcaster) BroadcastBlock(block *block.Block) {
	b.net.Broadcast(block)
}
