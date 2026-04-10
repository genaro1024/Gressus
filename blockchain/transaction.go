package blockchain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Transaction struct {
	ID                 string          `json:"id"`
	Type               TransactionType `json:"type"`
	SourceAddress      string          `json:"source_address"`
	DestinationAddress string          `json:"destination_address"`
	Amount             uint64          `json:"amount"`
	Coin               string          `json:"coin"`
	Timestamp          int64           `json:"timestamp"`
}

type transactionPayload struct {
	Type               TransactionType `json:"type"`
	SourceAddress      string          `json:"source_address"`
	DestinationAddress string          `json:"destination_address"`
	Amount             uint64          `json:"amount"`
	Coin               string          `json:"coin"`
	Timestamp          int64           `json:"timestamp"`
}

func NewTransaction(
	transactionType TransactionType,
	sourceAddress string,
	destinationAddress string,
	amount uint64,
	coin string,
	timestamp time.Time,
) (Transaction, error) {
	transaction := Transaction{
		Type:               transactionType,
		SourceAddress:      strings.TrimSpace(sourceAddress),
		DestinationAddress: strings.TrimSpace(destinationAddress),
		Amount:             amount,
		Coin:               strings.ToUpper(strings.TrimSpace(coin)),
		Timestamp:          timestamp.UTC().Unix(),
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

	if strings.TrimSpace(transaction.Coin) == "" {
		return errors.New("transaction coin is required")
	}

	if transaction.Timestamp <= 0 {
		return errors.New("transaction timestamp is required")
	}

	switch transaction.Type {
	case TransactionTypeTransfer:
		if strings.TrimSpace(transaction.SourceAddress) == "" {
			return errors.New("transfer source address is required")
		}
		if strings.TrimSpace(transaction.DestinationAddress) == "" {
			return errors.New("transfer destination address is required")
		}
		if transaction.SourceAddress == transaction.DestinationAddress {
			return errors.New("transfer source and destination must differ")
		}
	case TransactionTypeMint:
		if strings.TrimSpace(transaction.DestinationAddress) == "" {
			return errors.New("mint destination address is required")
		}
	case TransactionTypeBurn:
		if strings.TrimSpace(transaction.SourceAddress) == "" {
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
		Type:               transaction.Type,
		SourceAddress:      strings.TrimSpace(transaction.SourceAddress),
		DestinationAddress: strings.TrimSpace(transaction.DestinationAddress),
		Amount:             transaction.Amount,
		Coin:               strings.ToUpper(strings.TrimSpace(transaction.Coin)),
		Timestamp:          transaction.Timestamp,
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return Hash{}, err
	}

	return HashBytes(encoded), nil
}
