package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/genaro1024/Gressus/blockchain"
)

func main() {
	now := time.Now().UTC()

	genesisTransaction, err := blockchain.NewTransaction(
		blockchain.TransactionTypeMint,
		"",
		"gressus-treasury",
		100_000_000,
		"GRS",
		now,
	)
	if err != nil {
		exitWithError(err)
	}

	chain, err := blockchain.NewChain([]blockchain.Transaction{genesisTransaction}, 2, now)
	if err != nil {
		exitWithError(err)
	}

	transferTransaction, err := blockchain.NewTransaction(
		blockchain.TransactionTypeTransfer,
		"gressus-treasury",
		"validator-1",
		1_000,
		"GRS",
		now.Add(time.Second),
	)
	if err != nil {
		exitWithError(err)
	}

	if _, err := chain.AddBlock([]blockchain.Transaction{transferTransaction}, now.Add(time.Second)); err != nil {
		exitWithError(err)
	}

	if err := json.NewEncoder(os.Stdout).Encode(chain); err != nil {
		exitWithError(err)
	}
}

func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "gressus: %v\n", err)
	os.Exit(1)
}
