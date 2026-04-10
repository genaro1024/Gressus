package ledger

import (
	"strings"
	"testing"
	"time"
)

func TestNewChainMinesGenesisAndValidates(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transaction := mustMint(t, "treasury", 100, "GRS", timestamp)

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

func TestMineBlockLinksToPreviousBlock(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	genesisTransaction := mustMint(t, "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{genesisTransaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	transfer := mustTransfer(t, "treasury", "validator-1", 25, "GRS", timestamp.Add(time.Second))
	block, err := chain.MineBlock([]Transaction{transfer}, timestamp.Add(time.Second))
	if err != nil {
		t.Fatalf("MineBlock returned error: %v", err)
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
	transaction := mustMint(t, "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{transaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	chain.Blocks[0].Transactions[0].Amount = 101
	if err := chain.Validate(); err == nil {
		t.Fatal("expected validation to detect tampered transaction")
	}
}

func TestTransferRejectsInvalidPayload(t *testing.T) {
	_, err := NewTransfer("same", "same", 0, "GRS", time.Unix(1_700_000_000, 0).UTC())
	if err == nil {
		t.Fatal("expected invalid transaction payload to be rejected")
	}
}

func mustTransfer(
	t *testing.T,
	source string,
	destination string,
	amount uint64,
	asset string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewTransfer(source, destination, amount, asset, timestamp)
	if err != nil {
		t.Fatalf("NewTransfer returned error: %v", err)
	}

	return transaction
}

func mustMint(
	t *testing.T,
	destination string,
	amount uint64,
	asset string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewMint(destination, amount, asset, timestamp)
	if err != nil {
		t.Fatalf("NewMint returned error: %v", err)
	}

	return transaction
}

func mustBurn(
	t *testing.T,
	source string,
	amount uint64,
	asset string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewBurn(source, amount, asset, timestamp)
	if err != nil {
		t.Fatalf("NewBurn returned error: %v", err)
	}

	return transaction
}
