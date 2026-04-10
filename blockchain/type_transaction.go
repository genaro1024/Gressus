package blockchain

type TransactionType string

const (
	TransactionTypeTransfer TransactionType = "transfer"
	TransactionTypeMint     TransactionType = "mint"
	TransactionTypeBurn     TransactionType = "burn"
)

func (transactionType TransactionType) IsValid() bool {
	switch transactionType {
	case TransactionTypeTransfer, TransactionTypeMint, TransactionTypeBurn:
		return true
	default:
		return false
	}
}
