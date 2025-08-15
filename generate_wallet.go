package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"

	crypto "github.com/libp2p/go-libp2p/core/crypto"
	peer "github.com/libp2p/go-libp2p/core/peer"
)

type Wallet struct {
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
	PeerID     string `json:"peer_id"`
}

func GenerateWallet(path string) error {
	// ✅ Use new API — Ed25519 is widely used in libp2p
	priv, pub, err := crypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return fmt.Errorf("failed to generate key pair: %w", err)
	}

	privBytes, err := crypto.MarshalPrivateKey(priv)
	if err != nil {
		return fmt.Errorf("failed to marshal private key: %w", err)
	}

	pubBytes, err := crypto.MarshalPublicKey(pub)
	if err != nil {
		return fmt.Errorf("failed to marshal public key: %w", err)
	}

	pid, err := peer.IDFromPublicKey(pub)
	if err != nil {
		return fmt.Errorf("failed to get peer ID: %w", err)
	}

	w := Wallet{
		PrivateKey: fmt.Sprintf("%x", privBytes),
		PublicKey:  fmt.Sprintf("%x", pubBytes),
		PeerID:     pid.String(),
	}

	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal wallet: %w", err)
	}

	return os.WriteFile(path, data, 0600)
}
