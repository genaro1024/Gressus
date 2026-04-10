package mdbxstore

import (
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

const (
	dbChainMeta         = "chain_meta"
	dbBlocksByHeight    = "blocks_by_height"
	dbBlockHeightByHash = "block_height_by_hash"
	chainMetaKeyDefault = "default"
	repositorySchemaV1  = 1
)

type persistedChainMeta struct {
	SchemaVersion int    `json:"schema_version"`
	Difficulty    int    `json:"difficulty"`
	HeadHeight    uint64 `json:"head_height"`
	HeadHash      string `json:"head_hash"`
}

func encodeHeight(height uint64) []byte {
	encoded := make([]byte, 8)
	binary.BigEndian.PutUint64(encoded, height)
	return encoded
}

func decodeBlock(data []byte) (ledger.Block, error) {
	var block ledger.Block
	if err := json.Unmarshal(data, &block); err != nil {
		return ledger.Block{}, err
	}

	return block, nil
}

func encodeBlock(block ledger.Block) ([]byte, error) {
	return json.Marshal(block)
}

func decodeChainMeta(data []byte) (persistedChainMeta, error) {
	var meta persistedChainMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return persistedChainMeta{}, err
	}

	if meta.SchemaVersion != repositorySchemaV1 {
		return persistedChainMeta{}, fmt.Errorf("unsupported chain schema version: %d", meta.SchemaVersion)
	}

	return meta, nil
}

func encodeChainMeta(meta persistedChainMeta) ([]byte, error) {
	return json.Marshal(meta)
}
