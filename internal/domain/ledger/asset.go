package ledger

import (
	"errors"
	"strings"
)

type AssetSymbol string

func NewAssetSymbol(value string) (AssetSymbol, error) {
	symbol := AssetSymbol(strings.ToUpper(strings.TrimSpace(value)))
	if symbol == "" {
		return "", errors.New("asset symbol is required")
	}

	return symbol, nil
}

func (symbol AssetSymbol) Validate() error {
	if strings.TrimSpace(string(symbol)) == "" {
		return errors.New("asset symbol is required")
	}

	return nil
}

func (symbol AssetSymbol) String() string {
	return string(symbol)
}
