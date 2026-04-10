package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
)

type Hash [32]byte

func HashBytes(data []byte) Hash {
	return sha256.Sum256(data)
}

func (hash Hash) String() string {
	return hex.EncodeToString(hash[:])
}
