package storage

import (
	block "a/module"
	"sync"
)

type DB struct {
	path   string
	blocks map[[32]byte]*block.Block
	mu     sync.RWMutex
}

func NewDB(path string) *DB {
	return &DB{
		path:   path,
		blocks: make(map[[32]byte]*block.Block),
	}
}

func (db *DB) StoreBlock(block *block.Block) error {
	db.mu.Lock()
	db.blocks[block.ID] = block
	db.mu.Unlock()
	return nil
}

func (db *DB) GetBlock(id [32]byte) (*block.Block, error) {
	db.mu.RLock()
	block, ok := db.blocks[id]
	db.mu.RUnlock()
	if !ok {
		return nil, nil
	}
	return block, nil
}

func (db *DB) GetAllBlocks() []*block.Block {
	db.mu.RLock()
	defer db.mu.RUnlock()
	blocks := []*block.Block{}
	for _, b := range db.blocks {
		blocks = append(blocks, b)
	}
	return blocks
}
