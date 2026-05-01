//go:build !cgo

package mdbxstore

import (
	"errors"

	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

var ErrUnavailable = errors.New("mdbx persistence requires cgo and a C compiler")

type Repository struct{}

func Open(options Options) (*Repository, error) {
	return nil, ErrUnavailable
}

func (repository *Repository) Load() (*ledger.Chain, error) {
	return nil, ErrUnavailable
}

func (repository *Repository) Save(chain *ledger.Chain) error {
	return ErrUnavailable
}

func (repository *Repository) Close() error {
	return nil
}
