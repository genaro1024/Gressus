package ledger

import "errors"

var ErrChainNotFound = errors.New("chain not found")

type ChainRepository interface {
	Load() (*Chain, error)
	Save(chain *Chain) error
}
