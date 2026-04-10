//go:build cgo

package mdbxstore

import (
	"errors"
	"fmt"
	"os"

	"github.com/erigontech/mdbx-go/mdbx"
	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

var ErrUnavailable = errors.New("mdbx persistence requires cgo and a C compiler")

type Repository struct {
	env *mdbx.Env
}

func Open(options Options) (*Repository, error) {
	if options.Path == "" {
		return nil, errors.New("mdbx path is required")
	}

	if err := os.MkdirAll(options.Path, 0o755); err != nil {
		return nil, fmt.Errorf("create mdbx directory: %w", err)
	}

	env, err := mdbx.NewEnv("gressus-ledger")
	if err != nil {
		return nil, err
	}

	if err := env.SetOption(mdbx.OptMaxDB, options.MaxDatabases); err != nil {
		env.Close()
		return nil, err
	}

	if err := env.SetOption(mdbx.OptMaxReaders, options.MaxReaders); err != nil {
		env.Close()
		return nil, err
	}

	if err := env.SetGeometry(
		options.MapSizeLower,
		options.MapSizeNow,
		options.MapSizeUpper,
		options.GrowthStep,
		options.ShrinkThreshold,
		options.PageSize,
	); err != nil {
		env.Close()
		return nil, err
	}

	if err := env.SetSyncPeriod(options.SyncPeriod); err != nil {
		env.Close()
		return nil, err
	}

	if err := env.SetSyncBytes(options.SyncBytes); err != nil {
		env.Close()
		return nil, err
	}

	if err := env.Open(options.Path, options.EnvFlags, options.Mode); err != nil {
		env.Close()
		return nil, err
	}

	repository := &Repository{env: env}
	if err := repository.ensureSchema(); err != nil {
		_ = repository.Close()
		return nil, err
	}

	return repository, nil
}

func (repository *Repository) Load() (*ledger.Chain, error) {
	if repository == nil || repository.env == nil {
		return nil, ledger.ErrChainNotFound
	}

	var chain *ledger.Chain
	err := repository.env.View(func(txn *mdbx.Txn) error {
		metaDBI, err := txn.OpenDBISimple(dbChainMeta, 0)
		if err != nil {
			if mdbx.IsNotFound(err) {
				return ledger.ErrChainNotFound
			}
			return err
		}

		blocksDBI, err := txn.OpenDBISimple(dbBlocksByHeight, 0)
		if err != nil {
			if mdbx.IsNotFound(err) {
				return ledger.ErrChainNotFound
			}
			return err
		}

		metaBytes, err := txn.Get(metaDBI, []byte(chainMetaKeyDefault))
		if err != nil {
			if mdbx.IsNotFound(err) {
				return ledger.ErrChainNotFound
			}
			return err
		}

		meta, err := decodeChainMeta(metaBytes)
		if err != nil {
			return err
		}

		blocks := make([]ledger.Block, 0, meta.HeadHeight+1)
		for height := uint64(0); height <= meta.HeadHeight; height++ {
			blockBytes, err := txn.Get(blocksDBI, encodeHeight(height))
			if err != nil {
				if mdbx.IsNotFound(err) {
					return fmt.Errorf("missing block at height %d", height)
				}
				return err
			}

			block, err := decodeBlock(blockBytes)
			if err != nil {
				return err
			}

			blocks = append(blocks, block)
		}

		chain = &ledger.Chain{
			Blocks:     blocks,
			Difficulty: meta.Difficulty,
		}

		if err := chain.Validate(); err != nil {
			return err
		}

		headBlock := chain.Blocks[len(chain.Blocks)-1]
		if headBlock.Hash != meta.HeadHash {
			return errors.New("persisted chain head hash does not match metadata")
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return chain, nil
}

func (repository *Repository) Save(chain *ledger.Chain) error {
	if repository == nil || repository.env == nil {
		return errors.New("mdbx repository is not open")
	}

	if chain == nil {
		return errors.New("chain is nil")
	}

	if err := chain.Validate(); err != nil {
		return err
	}

	return repository.env.Update(func(txn *mdbx.Txn) error {
		metaDBI, blocksDBI, hashesDBI, err := repository.openWritableDBIs(txn)
		if err != nil {
			return err
		}

		previousMeta, hasPreviousMeta, err := readChainMeta(txn, metaDBI)
		if err != nil {
			return err
		}

		if hasPreviousMeta && previousMeta.HeadHeight >= uint64(len(chain.Blocks)) {
			for height := uint64(len(chain.Blocks)); height <= previousMeta.HeadHeight; height++ {
				if err := deleteBlockAtHeight(txn, blocksDBI, hashesDBI, height); err != nil {
					return err
				}
			}
		}

		for _, block := range chain.Blocks {
			if err := deleteHashIndexForHeightIfChanged(txn, blocksDBI, hashesDBI, block); err != nil {
				return err
			}

			encodedBlock, err := encodeBlock(block)
			if err != nil {
				return err
			}

			heightKey := encodeHeight(block.Index)
			if err := txn.Put(blocksDBI, heightKey, encodedBlock, 0); err != nil {
				return err
			}

			if err := txn.Put(hashesDBI, []byte(block.Hash), heightKey, 0); err != nil {
				return err
			}
		}

		headBlock := chain.Blocks[len(chain.Blocks)-1]
		meta := persistedChainMeta{
			SchemaVersion: repositorySchemaV1,
			Difficulty:    chain.Difficulty,
			HeadHeight:    headBlock.Index,
			HeadHash:      headBlock.Hash,
		}

		encodedMeta, err := encodeChainMeta(meta)
		if err != nil {
			return err
		}

		return txn.Put(metaDBI, []byte(chainMetaKeyDefault), encodedMeta, 0)
	})
}

func (repository *Repository) Close() error {
	if repository == nil || repository.env == nil {
		return nil
	}

	repository.env.Close()
	repository.env = nil
	return nil
}

func (repository *Repository) ensureSchema() error {
	return repository.env.Update(func(txn *mdbx.Txn) error {
		if _, err := txn.OpenDBISimple(dbChainMeta, mdbx.Create); err != nil {
			return err
		}

		if _, err := txn.OpenDBISimple(dbBlocksByHeight, mdbx.Create); err != nil {
			return err
		}

		if _, err := txn.OpenDBISimple(dbBlockHeightByHash, mdbx.Create); err != nil {
			return err
		}

		return nil
	})
}

func (repository *Repository) openWritableDBIs(txn *mdbx.Txn) (mdbx.DBI, mdbx.DBI, mdbx.DBI, error) {
	metaDBI, err := txn.OpenDBISimple(dbChainMeta, mdbx.Create)
	if err != nil {
		return 0, 0, 0, err
	}

	blocksDBI, err := txn.OpenDBISimple(dbBlocksByHeight, mdbx.Create)
	if err != nil {
		return 0, 0, 0, err
	}

	hashesDBI, err := txn.OpenDBISimple(dbBlockHeightByHash, mdbx.Create)
	if err != nil {
		return 0, 0, 0, err
	}

	return metaDBI, blocksDBI, hashesDBI, nil
}

func readChainMeta(txn *mdbx.Txn, metaDBI mdbx.DBI) (persistedChainMeta, bool, error) {
	metaBytes, err := txn.Get(metaDBI, []byte(chainMetaKeyDefault))
	if err != nil {
		if mdbx.IsNotFound(err) {
			return persistedChainMeta{}, false, nil
		}
		return persistedChainMeta{}, false, err
	}

	meta, err := decodeChainMeta(metaBytes)
	if err != nil {
		return persistedChainMeta{}, false, err
	}

	return meta, true, nil
}

func deleteBlockAtHeight(txn *mdbx.Txn, blocksDBI mdbx.DBI, hashesDBI mdbx.DBI, height uint64) error {
	heightKey := encodeHeight(height)
	blockBytes, err := txn.Get(blocksDBI, heightKey)
	if err != nil {
		if mdbx.IsNotFound(err) {
			return nil
		}
		return err
	}

	block, err := decodeBlock(blockBytes)
	if err != nil {
		return err
	}

	if err := txn.Del(hashesDBI, []byte(block.Hash), nil); err != nil && !mdbx.IsNotFound(err) {
		return err
	}

	if err := txn.Del(blocksDBI, heightKey, nil); err != nil && !mdbx.IsNotFound(err) {
		return err
	}

	return nil
}

func deleteHashIndexForHeightIfChanged(txn *mdbx.Txn, blocksDBI mdbx.DBI, hashesDBI mdbx.DBI, block ledger.Block) error {
	heightKey := encodeHeight(block.Index)
	existingBlockBytes, err := txn.Get(blocksDBI, heightKey)
	if err != nil {
		if mdbx.IsNotFound(err) {
			return nil
		}
		return err
	}

	existingBlock, err := decodeBlock(existingBlockBytes)
	if err != nil {
		return err
	}

	if existingBlock.Hash == block.Hash {
		return nil
	}

	if err := txn.Del(hashesDBI, []byte(existingBlock.Hash), nil); err != nil && !mdbx.IsNotFound(err) {
		return err
	}

	return nil
}
