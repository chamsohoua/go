package rpc

import (
	block "a/module"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

func (s *Server) GetBlockHandler(w http.ResponseWriter, r *http.Request) {
	idHex := r.URL.Query().Get("id")
	idBytes, err := hex.DecodeString(idHex)
	if err != nil || len(idBytes) != 32 {
		http.Error(w, "Invalid block ID", http.StatusBadRequest)
		return
	}
	var id [32]byte
	copy(id[:], idBytes)
	block, ok := s.node.GetBlock(id)
	if !ok {
		http.Error(w, "Block not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(block)
}

func (s *Server) BroadcastBlockHandler(w http.ResponseWriter, r *http.Request) {
	var block block.Block
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		http.Error(w, "Invalid block", http.StatusBadRequest)
		return
	}
	err := s.node.HandleBlock(&block)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Write([]byte("Block broadcasted"))
}
