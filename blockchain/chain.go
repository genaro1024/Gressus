package blockchain

import (
	"errors"
	"time"
)

type Chain struct {
	Blocks     []Block `json:"blocks"`
	Difficulty int     `json:"difficulty"`
}

func NewChain(genesisTransactions []Transaction, difficulty int, timestamp time.Time) (*Chain, error) {
	if difficulty < 0 {
		return nil, errors.New("difficulty must not be negative")
	}

	genesisBlock, err := NewBlock(0, "", genesisTransactions, timestamp)
	if err != nil {
		return nil, err
	}

	if err := genesisBlock.Mine(difficulty); err != nil {
		return nil, err
	}

	chain := &Chain{
		Blocks:     []Block{genesisBlock},
		Difficulty: difficulty,
	}

	return chain, nil
}

func (chain *Chain) AddBlock(transactions []Transaction, timestamp time.Time) (*Block, error) {
	if chain == nil {
		return nil, errors.New("chain is nil")
	}

	if len(chain.Blocks) == 0 {
		return nil, errors.New("chain has no genesis block")
	}

	previousBlock := chain.Blocks[len(chain.Blocks)-1]
	block, err := NewBlock(previousBlock.Index+1, previousBlock.Hash, transactions, timestamp)
	if err != nil {
		return nil, err
	}

	if err := block.Mine(chain.Difficulty); err != nil {
		return nil, err
	}

	if err := block.Validate(&previousBlock, chain.Difficulty); err != nil {
		return nil, err
	}

	chain.Blocks = append(chain.Blocks, block)
	return &chain.Blocks[len(chain.Blocks)-1], nil
}

func (chain Chain) Validate() error {
	if chain.Difficulty < 0 {
		return errors.New("difficulty must not be negative")
	}

	if len(chain.Blocks) == 0 {
		return errors.New("chain has no blocks")
	}

	for index := range chain.Blocks {
		var previousBlock *Block
		if index > 0 {
			previousBlock = &chain.Blocks[index-1]
		}

		if err := chain.Blocks[index].Validate(previousBlock, chain.Difficulty); err != nil {
			return err
		}
	}

	return nil
}
