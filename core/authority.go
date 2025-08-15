package core

import (
	"encoding/json"
	"os"
)

type Wallet struct {
	WalletAddress string `json:"wallet_address"`
	PeerID        string `json:"peer_id"`
	PublicKey     string `json:"public_key"`
	PrivateKey    string `json:"private_key"`
	Role          string `json:"role"`
}

type AuthoritySet struct {
	Validators map[string]*Wallet // PublicKey -> Wallet
	Peers      map[string]*Wallet // PeerID -> Wallet
}

func LoadAuthoritySet(path string) (*AuthoritySet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var wallets []Wallet
	err = json.Unmarshal(data, &wallets)
	if err != nil {
		return nil, err
	}
	validators := make(map[string]*Wallet)
	peers := make(map[string]*Wallet)
	for _, w := range wallets {
		if w.Role == "validator" {
			validators[w.PublicKey] = &w
		}
		peers[w.PeerID] = &w
	}
	return &AuthoritySet{Validators: validators, Peers: peers}, nil
}

func (a *AuthoritySet) IsValidator(pubKey string) bool {
	_, ok := a.Validators[pubKey]
	return ok
}

func (a *AuthoritySet) GetPeer(pubID string) (*Wallet, bool) {
	w, ok := a.Peers[pubID]
	return w, ok
}


// NewEmptyAuthoritySet returns an empty AuthoritySet (helpers for startup)
func NewEmptyAuthoritySet() *AuthoritySet {
	return &AuthoritySet{
		Validators: make(map[string]*Wallet),
		Peers:      make(map[string]*Wallet),
	}
}
