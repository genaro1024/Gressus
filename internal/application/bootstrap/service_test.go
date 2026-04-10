package bootstrap

import (
	"testing"
	"time"
)

func TestBuildDemoChainCreatesValidAggregateFlow(t *testing.T) {
	service := Service{Difficulty: 1}

	chain, err := service.BuildDemoChain(time.Unix(1_700_000_000, 0).UTC())
	if err != nil {
		t.Fatalf("BuildDemoChain returned error: %v", err)
	}

	if len(chain.Blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(chain.Blocks))
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("demo chain should validate: %v", err)
	}
}
