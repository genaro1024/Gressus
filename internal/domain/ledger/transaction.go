package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Transaction struct {
	ID          string          `json:"id"`
	Type        TransactionType `json:"type"`
	Source      Address         `json:"source_address"`
	Destination Address         `json:"destination_address"`
	Amount      uint64          `json:"amount"`
	Asset       AssetSymbol     `json:"asset"`
	Timestamp   int64           `json:"timestamp"`
}

type transactionPayload struct {
	Type        TransactionType `json:"type"`
	Source      string          `json:"source_address"`
	Destination string          `json:"destination_address"`
	Amount      uint64          `json:"amount"`
	Asset       string          `json:"asset"`
	Timestamp   int64           `json:"timestamp"`
}

func NewTransfer(source string, destination string, amount uint64, asset string, timestamp time.Time) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	return newTransaction(
		TransactionTypeTransfer,
		NormalizeAddress(source),
		NormalizeAddress(destination),
		amount,
		assetSymbol,
		timestamp,
	)
}

func NewMint(destination string, amount uint64, asset string, timestamp time.Time) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	return newTransaction(
		TransactionTypeMint,
		NormalizeAddress(""),
		NormalizeAddress(destination),
		amount,
		assetSymbol,
		timestamp,
	)
}

func NewBurn(source string, amount uint64, asset string, timestamp time.Time) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	return newTransaction(
		TransactionTypeBurn,
		NormalizeAddress(source),
		NormalizeAddress(""),
		amount,
		assetSymbol,
		timestamp,
	)
}

func newTransaction(
	transactionType TransactionType,
	source Address,
	destination Address,
	amount uint64,
	asset AssetSymbol,
	timestamp time.Time,
) (Transaction, error) {
	transaction := Transaction{
		Type:        transactionType,
		Source:      source,
		Destination: destination,
		Amount:      amount,
		Asset:       asset,
		Timestamp:   timestamp.UTC().Unix(),
	}

	if err := transaction.Validate(); err != nil {
		return Transaction{}, err
	}

	hash, err := transaction.Hash()
	if err != nil {
		return Transaction{}, err
	}

	transaction.ID = hash.String()
	return transaction, nil
}

func (transaction Transaction) Validate() error {
	if !transaction.Type.IsValid() {
		return fmt.Errorf("invalid transaction type: %s", transaction.Type)
	}

	if transaction.Amount == 0 {
		return errors.New("transaction amount must be greater than zero")
	}

	if err := transaction.Asset.Validate(); err != nil {
		return err
	}

	if transaction.Timestamp <= 0 {
		return errors.New("transaction timestamp is required")
	}

	switch transaction.Type {
	case TransactionTypeTransfer:
		if transaction.Source.IsZero() {
			return errors.New("transfer source address is required")
		}
		if transaction.Destination.IsZero() {
			return errors.New("transfer destination address is required")
		}
		if transaction.Source == transaction.Destination {
			return errors.New("transfer source and destination must differ")
		}
	case TransactionTypeMint:
		if transaction.Destination.IsZero() {
			return errors.New("mint destination address is required")
		}
	case TransactionTypeBurn:
		if transaction.Source.IsZero() {
			return errors.New("burn source address is required")
		}
	}

	if transaction.ID != "" {
		hash, err := transaction.Hash()
		if err != nil {
			return err
		}
		if transaction.ID != hash.String() {
			return errors.New("transaction id does not match transaction payload")
		}
	}

	return nil
}

func (transaction Transaction) Hash() (Hash, error) {
	payload := transactionPayload{
		Type:        transaction.Type,
		Source:      transaction.Source.String(),
		Destination: transaction.Destination.String(),
		Amount:      transaction.Amount,
		Asset:       transaction.Asset.String(),
		Timestamp:   transaction.Timestamp,
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return Hash{}, err
	}

	return HashBytes(encoded), nil
}
