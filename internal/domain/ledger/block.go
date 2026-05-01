package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Block struct {
	Index        uint64        `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	StateRoot    string        `json:"state_root,omitempty"`
	MerkleRoot   string        `json:"merkle_root"`
	Hash         string        `json:"hash"`
	PreviousHash string        `json:"previous_hash"`
	Nonce        uint64        `json:"nonce"`
}

type blockPayload struct {
	Index        uint64        `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	StateRoot    string        `json:"state_root,omitempty"`
	MerkleRoot   string        `json:"merkle_root"`
	PreviousHash string        `json:"previous_hash"`
	Nonce        uint64        `json:"nonce"`
}

func NewBlock(index uint64, previousHash string, transactions []Transaction, stateRoot string, timestamp time.Time) (Block, error) {
	if len(transactions) == 0 {
		return Block{}, errors.New("block must include at least one transaction")
	}
	if strings.TrimSpace(stateRoot) == "" {
		return Block{}, errors.New("block state root is required")
	}

	for _, transaction := range transactions {
		if err := transaction.Validate(); err != nil {
			return Block{}, err
		}
	}

	merkleRoot, err := MerkleRoot(transactions)
	if err != nil {
		return Block{}, err
	}

	block := Block{
		Index:        index,
		Timestamp:    timestamp.UTC().Unix(),
		Transactions: append([]Transaction(nil), transactions...),
		StateRoot:    strings.TrimSpace(stateRoot),
		MerkleRoot:   merkleRoot,
		PreviousHash: strings.TrimSpace(previousHash),
	}

	hash, err := block.CalculateHash()
	if err != nil {
		return Block{}, err
	}
	block.Hash = hash

	return block, nil
}

func (block *Block) Mine(difficulty int) error {
	if difficulty < 0 {
		return errors.New("difficulty must not be negative")
	}

	target := strings.Repeat("0", difficulty)
	for {
		hash, err := block.CalculateHash()
		if err != nil {
			return err
		}
		block.Hash = hash

		if strings.HasPrefix(block.Hash, target) {
			return nil
		}

		block.Nonce++
	}
}

func (block Block) Validate(previousBlock *Block, difficulty int) error {
	if difficulty < 0 {
		return errors.New("difficulty must not be negative")
	}

	if len(block.Transactions) == 0 {
		return errors.New("block must include at least one transaction")
	}

	if block.Timestamp <= 0 {
		return errors.New("block timestamp is required")
	}

	for _, transaction := range block.Transactions {
		if err := transaction.Validate(); err != nil {
			return err
		}
	}
	if strings.TrimSpace(block.StateRoot) == "" {
		for _, transaction := range block.Transactions {
			if transaction.Type.IsContract() {
				return errors.New("contract blocks must include a state root")
			}
		}
	}

	merkleRoot, err := MerkleRoot(block.Transactions)
	if err != nil {
		return err
	}
	if block.MerkleRoot != merkleRoot {
		return errors.New("block merkle root does not match transactions")
	}

	hash, err := block.CalculateHash()
	if err != nil {
		return err
	}
	if block.Hash != hash {
		return errors.New("block hash does not match block payload")
	}

	if !strings.HasPrefix(block.Hash, strings.Repeat("0", difficulty)) {
		return errors.New("block hash does not satisfy proof of work difficulty")
	}

	if previousBlock == nil {
		if block.Index != 0 {
			return errors.New("genesis block index must be zero")
		}
		if block.PreviousHash != "" {
			return errors.New("genesis block previous hash must be empty")
		}
		return nil
	}

	if block.Index != previousBlock.Index+1 {
		return fmt.Errorf("block index must follow previous block: got %d after %d", block.Index, previousBlock.Index)
	}

	if block.PreviousHash != previousBlock.Hash {
		return errors.New("block previous hash does not match previous block hash")
	}

	if block.Timestamp < previousBlock.Timestamp {
		return errors.New("block timestamp must not be earlier than previous block")
	}

	return nil
}

func (block Block) CalculateHash() (string, error) {
	payload := blockPayload{
		Index:        block.Index,
		Timestamp:    block.Timestamp,
		Transactions: block.Transactions,
		StateRoot:    block.StateRoot,
		MerkleRoot:   block.MerkleRoot,
		PreviousHash: block.PreviousHash,
		Nonce:        block.Nonce,
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	return HashBytes(encoded).String(), nil
}
