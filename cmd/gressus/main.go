package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/genaro1024/Gressus/internal/application/bootstrap"
	"github.com/genaro1024/Gressus/internal/infrastructure/persistence/mdbxstore"
)

func main() {
	repository, err := openRepository()
	if err != nil {
		exitWithError(err)
	}
	if repository != nil {
		defer func() {
			if closeErr := repository.Close(); closeErr != nil {
				exitWithError(closeErr)
			}
		}()
	}

	service := bootstrap.Service{
		Difficulty: 2,
		Chains:     repository,
	}
	chain, err := service.LoadOrCreateDemoChain(time.Now().UTC())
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

func openRepository() (*mdbxstore.Repository, error) {
	dataDir := os.Getenv("GRESSUS_DATA_DIR")
	if dataDir == "" {
		dataDir = filepath.Join("data", "mdbx")
	}

	repository, err := mdbxstore.Open(mdbxstore.DefaultOptions(dataDir))
	if errors.Is(err, mdbxstore.ErrUnavailable) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return repository, nil
}
