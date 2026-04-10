//go:build cgo

package mdbxstore

import (
	"testing"
	"time"

	"github.com/erigontech/mdbx-go/mdbx"
	"github.com/genaro1024/Gressus/internal/application/bootstrap"
)

func TestRepositoryPersistsAndLoadsChain(t *testing.T) {
	repository, err := Open(DefaultOptions(t.TempDir()))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer func() {
		if closeErr := repository.Close(); closeErr != nil {
			t.Fatalf("Close returned error: %v", closeErr)
		}
	}()

	service := bootstrap.Service{
		Difficulty: 1,
		Chains:     repository,
	}

	createdChain, err := service.LoadOrCreateDemoChain(time.Unix(1_700_000_000, 0).UTC())
	if err != nil {
		t.Fatalf("LoadOrCreateDemoChain returned error: %v", err)
	}

	loadedChain, err := repository.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(loadedChain.Blocks) != len(createdChain.Blocks) {
		t.Fatalf("expected %d blocks, got %d", len(createdChain.Blocks), len(loadedChain.Blocks))
	}

	if loadedChain.Blocks[len(loadedChain.Blocks)-1].Hash != createdChain.Blocks[len(createdChain.Blocks)-1].Hash {
		t.Fatal("expected persisted head hash to match created chain")
	}
}

func TestRepositoryReplacesHashIndexEntriesWhenChainChanges(t *testing.T) {
	repository, err := Open(DefaultOptions(t.TempDir()))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer func() {
		if closeErr := repository.Close(); closeErr != nil {
			t.Fatalf("Close returned error: %v", closeErr)
		}
	}()

	service := bootstrap.Service{Difficulty: 1}

	firstChain, err := service.BuildDemoChain(time.Unix(1_700_000_000, 0).UTC())
	if err != nil {
		t.Fatalf("BuildDemoChain returned error: %v", err)
	}

	secondChain, err := service.BuildDemoChain(time.Unix(1_700_000_100, 0).UTC())
	if err != nil {
		t.Fatalf("BuildDemoChain returned error: %v", err)
	}

	firstHeadHash := firstChain.Blocks[len(firstChain.Blocks)-1].Hash
	secondHeadHash := secondChain.Blocks[len(secondChain.Blocks)-1].Hash
	if firstHeadHash == secondHeadHash {
		t.Fatal("expected chains built from different timestamps to produce different head hashes")
	}

	if err := repository.Save(firstChain); err != nil {
		t.Fatalf("Save returned error for first chain: %v", err)
	}

	if err := repository.Save(secondChain); err != nil {
		t.Fatalf("Save returned error for second chain: %v", err)
	}

	err = repository.env.View(func(txn *mdbx.Txn) error {
		hashesDBI, err := txn.OpenDBISimple(dbBlockHeightByHash, 0)
		if err != nil {
			return err
		}

		if _, err := txn.Get(hashesDBI, []byte(firstHeadHash)); err == nil {
			t.Fatal("expected overwritten head hash index to be removed")
		} else if !mdbx.IsNotFound(err) {
			return err
		}

		heightKey, err := txn.Get(hashesDBI, []byte(secondHeadHash))
		if err != nil {
			return err
		}

		if len(heightKey) != 8 {
			t.Fatalf("expected encoded block height, got %d bytes", len(heightKey))
		}

		return nil
	})
	if err != nil {
		t.Fatalf("View returned error: %v", err)
	}
}
