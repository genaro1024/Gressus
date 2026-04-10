package blockchain

import (
	"testing"
	"time"
)

func TestMerkleRootIsDeterministic(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transactions := []Transaction{
		mustTransaction(t, TransactionTypeMint, "", "treasury", 100, "GRS", timestamp),
		mustTransaction(t, TransactionTypeTransfer, "treasury", "validator-1", 10, "GRS", timestamp.Add(time.Second)),
		mustTransaction(t, TransactionTypeBurn, "treasury", "", 5, "GRS", timestamp.Add(2*time.Second)),
	}

	firstRoot, err := MerkleRoot(transactions)
	if err != nil {
		t.Fatalf("MerkleRoot returned error: %v", err)
	}

	secondRoot, err := MerkleRoot(transactions)
	if err != nil {
		t.Fatalf("MerkleRoot returned error: %v", err)
	}

	if firstRoot != secondRoot {
		t.Fatalf("expected deterministic root, got %s and %s", firstRoot, secondRoot)
	}

	if len(firstRoot) != 64 {
		t.Fatalf("expected sha256 hex root length 64, got %d", len(firstRoot))
	}
}

func TestMerkleRootForEmptyTransactionSet(t *testing.T) {
	root, err := MerkleRoot(nil)
	if err != nil {
		t.Fatalf("MerkleRoot returned error: %v", err)
	}

	if root != HashBytes(nil).String() {
		t.Fatalf("unexpected empty merkle root: %s", root)
	}
}
