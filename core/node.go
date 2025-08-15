package core

import (
	block "a/module"
	"a/storage"
	"sync"
)

type Node struct {
	cfg       *Config
	db        *storage.DB
	consensus *Consensus
	blocks    map[[32]byte]*block.Block
	mu        sync.RWMutex
}

func NewNode(cfg *Config, db *storage.DB, consensus *Consensus) *Node {
	return &Node{
		cfg:       cfg,
		db:        db,
		consensus: consensus,
		blocks:    make(map[[32]byte]*block.Block),
	}
}

func (n *Node) Start() {
	// Optionally: sync blocks from db on startup
	blocks := n.db.GetAllBlocks()
	for _, b := range blocks {
		n.blocks[b.ID] = b
	}
}

func (n *Node) HandleBlock(block *block.Block) error {
	if err := n.consensus.ProcessBlock(block); err != nil {
		return err
	}
	n.mu.Lock()
	n.blocks[block.ID] = block
	n.mu.Unlock()
	n.db.StoreBlock(block)
	return nil
}

func (n *Node) GetBlock(id [32]byte) (*block.Block, bool) {
	n.mu.RLock()
	block, ok := n.blocks[id]
	n.mu.RUnlock()
	return block, ok
}
