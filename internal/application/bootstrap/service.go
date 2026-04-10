package bootstrap

import (
	"errors"
	"reflect"
	"time"

	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

type Service struct {
	Difficulty int
	Chains     ledger.ChainRepository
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

func (service Service) LoadOrCreateDemoChain(now time.Time) (*ledger.Chain, error) {
	if !hasChainRepository(service.Chains) {
		return service.BuildDemoChain(now)
	}

	chain, err := service.Chains.Load()
	if err == nil {
		if err := chain.Validate(); err != nil {
			return nil, err
		}
		return chain, nil
	}

	if !errors.Is(err, ledger.ErrChainNotFound) {
		return nil, err
	}

	chain, err = service.BuildDemoChain(now)
	if err != nil {
		return nil, err
	}

	if err := service.Chains.Save(chain); err != nil {
		return nil, err
	}

	return chain, nil
}

func hasChainRepository(repository ledger.ChainRepository) bool {
	if repository == nil {
		return false
	}

	value := reflect.ValueOf(repository)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !value.IsNil()
	default:
		return true
	}
}
