package bootstrap

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

func TestBuildDemoChainCreatesValidAggregateFlow(t *testing.T) {
	service := Service{Difficulty: 1}

	chain, err := service.BuildDemoChain(time.Unix(1_700_000_000, 0).UTC())
	if err != nil {
		t.Fatalf("BuildDemoChain returned error: %v", err)
	}

	if len(chain.Blocks) != 6 {
		t.Fatalf("expected 6 blocks, got %d", len(chain.Blocks))
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("demo chain should validate: %v", err)
	}

	merchantBalance, err := chain.BalanceOf("merchant-1", "GRS")
	if err != nil {
		t.Fatalf("BalanceOf returned error: %v", err)
	}
	if merchantBalance != 2_500 {
		t.Fatalf("expected merchant-1 to receive 2500 GRS from escrow, got %d", merchantBalance)
	}

	validator, err := chain.AuditValidatorByAddress("validator-1")
	if err != nil {
		t.Fatalf("AuditValidatorByAddress returned error: %v", err)
	}
	if validator.Stake != 10_000 {
		t.Fatalf("expected validator-1 to keep a 10000 GRS stake, got %d", validator.Stake)
	}
}

func TestLoadOrCreateDemoChainPersistsAggregate(t *testing.T) {
	repository := &memoryChainRepository{}
	service := Service{
		Difficulty: 1,
		Chains:     repository,
	}

	firstChain, err := service.LoadOrCreateDemoChain(time.Unix(1_700_000_000, 0).UTC())
	if err != nil {
		t.Fatalf("LoadOrCreateDemoChain returned error: %v", err)
	}

	secondChain, err := service.LoadOrCreateDemoChain(time.Unix(1_700_000_010, 0).UTC())
	if err != nil {
		t.Fatalf("LoadOrCreateDemoChain returned error on reload: %v", err)
	}

	if repository.saveCount != 1 {
		t.Fatalf("expected chain to be persisted once, got %d", repository.saveCount)
	}

	if len(firstChain.Blocks) != 6 || len(secondChain.Blocks) != 6 {
		t.Fatalf("expected persisted chain with 6 blocks, got %d and %d", len(firstChain.Blocks), len(secondChain.Blocks))
	}

	if secondChain.Blocks[1].Hash != firstChain.Blocks[1].Hash {
		t.Fatal("expected second load to reuse persisted chain")
	}
}

func TestLoadOrCreateDemoChainFallsBackWhenRepositoryIsTypedNil(t *testing.T) {
	var repository *memoryChainRepository
	service := Service{
		Difficulty: 1,
		Chains:     repository,
	}

	chain, err := service.LoadOrCreateDemoChain(time.Unix(1_700_000_000, 0).UTC())
	if err != nil {
		t.Fatalf("LoadOrCreateDemoChain returned error: %v", err)
	}

	if len(chain.Blocks) != 6 {
		t.Fatalf("expected fallback demo chain with 6 blocks, got %d", len(chain.Blocks))
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("fallback demo chain should validate: %v", err)
	}
}

type memoryChainRepository struct {
	chain     *ledger.Chain
	saveCount int
}

func (repository *memoryChainRepository) Load() (*ledger.Chain, error) {
	if repository.chain == nil {
		return nil, ledger.ErrChainNotFound
	}

	return cloneChain(repository.chain)
}

func (repository *memoryChainRepository) Save(chain *ledger.Chain) error {
	clonedChain, err := cloneChain(chain)
	if err != nil {
		return err
	}

	repository.chain = clonedChain
	repository.saveCount++
	return nil
}

func cloneChain(chain *ledger.Chain) (*ledger.Chain, error) {
	encoded, err := json.Marshal(chain)
	if err != nil {
		return nil, err
	}

	var clonedChain ledger.Chain
	if err := json.Unmarshal(encoded, &clonedChain); err != nil {
		return nil, err
	}

	return &clonedChain, nil
}
