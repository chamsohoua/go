package core

import (
	block "a/module"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/hex"
	"errors"
	"math/big"
)

var (
	ErrNotValidator     = errors.New("not a validator")
	ErrInvalidSignature = errors.New("invalid block signature")
)

type Consensus struct {
	AuthoritySet *AuthoritySet
}

func NewConsensus(authSet *AuthoritySet) *Consensus {
	return &Consensus{AuthoritySet: authSet}
}

func hexToECDSAPublicKey(hexStr string) (*ecdsa.PublicKey, error) {
	pubBytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, err
	}
	if len(pubBytes) != 64 {
		return nil, errors.New("public key length is not 64 bytes")
	}
	x := big.NewInt(0).SetBytes(pubBytes[:32])
	y := big.NewInt(0).SetBytes(pubBytes[32:])
	return &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}, nil
}

func VerifySignature(pubKeyHex string, data, signature []byte) bool {
	pubKey, err := hexToECDSAPublicKey(pubKeyHex)
	if err != nil {
		return false
	}
	if len(signature) != 64 {
		return false
	}
	r := big.NewInt(0).SetBytes(signature[:32])
	s := big.NewInt(0).SetBytes(signature[32:])
	hash := GenerateID(data)
	return ecdsa.Verify(pubKey, hash[:], r, s)
}

func (c *Consensus) ProcessBlock(block *block.Block) error {
	if !c.AuthoritySet.IsValidator(block.Proposer) {
		return ErrNotValidator
	}
	if !VerifySignature(block.Proposer, block.Data, block.Signature) {
		return ErrInvalidSignature
	}
	return nil
}
