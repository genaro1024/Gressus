package blockchain

import (
	"strings"
	"testing"
	"time"
)

func TestNewChainMinesGenesisAndValidates(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transaction := mustTransaction(t, TransactionTypeMint, "", "treasury", 100, "GRS", timestamp)

	chain, err := NewChain([]Transaction{transaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	if len(chain.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(chain.Blocks))
	}

	if !strings.HasPrefix(chain.Blocks[0].Hash, "0") {
		t.Fatalf("expected mined hash to satisfy difficulty, got %s", chain.Blocks[0].Hash)
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("chain should validate: %v", err)
	}
}

func TestAddBlockLinksToPreviousBlock(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	genesisTransaction := mustTransaction(t, TransactionTypeMint, "", "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{genesisTransaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	transfer := mustTransaction(t, TransactionTypeTransfer, "treasury", "validator-1", 25, "GRS", timestamp.Add(time.Second))
	block, err := chain.AddBlock([]Transaction{transfer}, timestamp.Add(time.Second))
	if err != nil {
		t.Fatalf("AddBlock returned error: %v", err)
	}

	if block.PreviousHash != chain.Blocks[0].Hash {
		t.Fatalf("expected block to link to previous hash")
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("chain should validate: %v", err)
	}
}

func TestValidateDetectsTampering(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transaction := mustTransaction(t, TransactionTypeMint, "", "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{transaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	chain.Blocks[0].Transactions[0].Amount = 101
	if err := chain.Validate(); err == nil {
		t.Fatal("expected validation to detect tampered transaction")
	}
}

func TestTransactionRejectsInvalidPayload(t *testing.T) {
	_, err := NewTransaction(TransactionTypeTransfer, "same", "same", 0, "GRS", time.Unix(1_700_000_000, 0).UTC())
	if err == nil {
		t.Fatal("expected invalid transaction payload to be rejected")
	}
}

func mustTransaction(
	t *testing.T,
	transactionType TransactionType,
	sourceAddress string,
	destinationAddress string,
	amount uint64,
	coin string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewTransaction(transactionType, sourceAddress, destinationAddress, amount, coin, timestamp)
	if err != nil {
		t.Fatalf("NewTransaction returned error: %v", err)
	}

	return transaction
}
