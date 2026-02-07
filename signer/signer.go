package signer

import (
	"encoding/hex"
	"crypto/ecdsa"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

// Signer wraps a private key and chain ID for signing
type Signer struct {
	PrivateKey *ecdsa.PrivateKey
	ChainID    int
}

// NewSigner creates a signer from a hex-encoded private key and chain ID
func NewSigner(privateKeyHex string, chainID int) (*Signer, error) {
	key, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, err
	}
	return &Signer{PrivateKey: key, ChainID: chainID}, nil
}

// Address returns the Ethereum address of the signer
func (s *Signer) Address() string {
	return crypto.PubkeyToAddress(s.PrivateKey.PublicKey).Hex()
}

// GetChainID returns the chain ID
func (s *Signer) GetChainID() int {
	return s.ChainID
}

// Sign signs a message hash (32 bytes) and returns the signature as hex (0x-prefixed)
func (s *Signer) Sign(messageHash []byte) (string, error) {
	sig, err := crypto.Sign(messageHash, s.PrivateKey)
	if err != nil {
		return "", err
	}
	return "0x" + hex.EncodeToString(sig), nil
}

// SignHash signs a hash and returns signature bytes (for go-order-utils compatibility)
func (s *Signer) SignHash(hash []byte) ([]byte, error) {
	return crypto.Sign(hash, s.PrivateKey)
}

// PrivateKey returns the key for use with go-order-utils builder
func (s *Signer) Key() *ecdsa.PrivateKey {
	return s.PrivateKey
}

// Account returns the go-ethereum account (for compatibility)
func (s *Signer) Account() accounts.Account {
	return accounts.Account{Address: crypto.PubkeyToAddress(s.PrivateKey.PublicKey)}
}

var _ interface {
	Address() string
	GetChainID() int
	Sign([]byte) (string, error)
} = (*Signer)(nil)
