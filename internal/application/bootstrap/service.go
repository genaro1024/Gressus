package bootstrap

import (
	"time"

	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

type Service struct {
	Difficulty int
}

func (service Service) BuildDemoChain(now time.Time) (*ledger.Chain, error) {
	genesisTransaction, err := ledger.NewMint(
		"gressus-treasury",
		100_000_000,
		"GRS",
		now,
	)
	if err != nil {
		return nil, err
	}

	chain, err := ledger.NewChain([]ledger.Transaction{genesisTransaction}, service.Difficulty, now)
	if err != nil {
		return nil, err
	}

	transferTransaction, err := ledger.NewTransfer(
		"gressus-treasury",
		"validator-1",
		1_000,
		"GRS",
		now.Add(time.Second),
	)
	if err != nil {
		return nil, err
	}

	if _, err := chain.MineBlock([]ledger.Transaction{transferTransaction}, now.Add(time.Second)); err != nil {
		return nil, err
	}

	if err := chain.Validate(); err != nil {
		return nil, err
	}

	return chain, nil
}
