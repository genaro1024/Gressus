package ledger

import "strings"

type Address string

func NormalizeAddress(value string) Address {
	return Address(strings.TrimSpace(value))
}

func (address Address) IsZero() bool {
	return strings.TrimSpace(string(address)) == ""
}

func (address Address) String() string {
	return string(address)
}
