package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/genaro1024/Gressus/internal/application/bootstrap"
)

func main() {
	service := bootstrap.Service{Difficulty: 2}
	chain, err := service.BuildDemoChain(time.Now().UTC())
	if err != nil {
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
