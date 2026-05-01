package bootstrap

import (
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/genaro1024/Gressus/internal/domain/ledger"
)

type Service struct {
	Difficulty int
	Chains     ledger.ChainRepository
}

func (service Service) BuildDemoChain(now time.Time) (*ledger.Chain, error) {
	genesisTransactions, err := buildGenesisTransactions(now)
	if err != nil {
		return nil, err
	}

	chain, err := ledger.NewChain(genesisTransactions, service.Difficulty, now)
	if err != nil {
		return nil, err
	}

	validatorRegistrationTransactions, err := buildAuditValidatorRegistrations(now.Add(time.Second))
	if err != nil {
		return nil, err
	}

	if _, err := chain.MineBlock(validatorRegistrationTransactions, now.Add(time.Second)); err != nil {
		return nil, err
	}

	templateHash := ledger.HashBytes([]byte("built-in:escrow:v1")).String()
	transferTransaction, err := ledger.NewTransfer(
		"gressus-treasury",
		"validator-1",
		1_000,
		"GRS",
		now.Add(2*time.Second),
	)
	if err != nil {
		return nil, err
	}

	auditRequestTransaction, err := ledger.NewContractAuditRequest(
		"gressus-treasury",
		"escrow",
		templateHash,
		"audit_policy_v1",
		1_000,
		now.Add(2*time.Second),
	)
	if err != nil {
		return nil, err
	}

	if _, err := chain.MineBlock([]ledger.Transaction{transferTransaction, auditRequestTransaction}, now.Add(2*time.Second)); err != nil {
		return nil, err
	}

	auditAttestationTransactions, err := buildContractAuditAttestations(auditRequestTransaction.ID, now.Add(3*time.Second))
	if err != nil {
		return nil, err
	}

	if _, err := chain.MineBlock(auditAttestationTransactions, now.Add(3*time.Second)); err != nil {
		return nil, err
	}

	deployContractTransaction, err := ledger.NewContractDeploy(
		"gressus-treasury",
		"demo-escrow",
		"escrow",
		templateHash,
		2_500,
		"GRS",
		[]ledger.ContractArgument{
			{Key: "beneficiary", Value: "merchant-1"},
			{Key: "arbiter", Value: "validator-1"},
		},
		now.Add(4*time.Second),
	)
	if err != nil {
		return nil, err
	}

	if _, err := chain.MineBlock([]ledger.Transaction{deployContractTransaction}, now.Add(4*time.Second)); err != nil {
		return nil, err
	}

	releaseContractTransaction, err := ledger.NewContractCall(
		"validator-1",
		"demo-escrow",
		"release",
		"GRS",
		nil,
		now.Add(5*time.Second),
	)
	if err != nil {
		return nil, err
	}

	if _, err := chain.MineBlock([]ledger.Transaction{releaseContractTransaction}, now.Add(5*time.Second)); err != nil {
		return nil, err
	}

	if err := chain.Validate(); err != nil {
		return nil, err
	}

	return chain, nil
}

func buildGenesisTransactions(now time.Time) ([]ledger.Transaction, error) {
	genesisTransactions := make([]ledger.Transaction, 0, 11)

	genesisTreasuryTransaction, err := ledger.NewMint(
		"gressus-treasury",
		100_000_000,
		"GRS",
		now,
	)
	if err != nil {
		return nil, err
	}
	genesisTransactions = append(genesisTransactions, genesisTreasuryTransaction)

	for validatorIndex := 1; validatorIndex <= 10; validatorIndex++ {
		transaction, err := ledger.NewMint(
			fmt.Sprintf("validator-%d", validatorIndex),
			15_000,
			"GRS",
			now,
		)
		if err != nil {
			return nil, err
		}

		genesisTransactions = append(genesisTransactions, transaction)
	}

	return genesisTransactions, nil
}

func buildAuditValidatorRegistrations(timestamp time.Time) ([]ledger.Transaction, error) {
	transactions := make([]ledger.Transaction, 0, 10)

	for validatorIndex := 1; validatorIndex <= 10; validatorIndex++ {
		transaction, err := ledger.NewAuditValidatorRegister(
			fmt.Sprintf("validator-%d", validatorIndex),
			10_000,
			fmt.Sprintf("https://validator-%d.gressus.example", validatorIndex),
			ledger.KYCProof{
				Provider:       "gressus_kyc_v1",
				SubjectHash:    ledger.HashBytes([]byte(fmt.Sprintf("subject:validator-%d", validatorIndex))).String(),
				CredentialHash: ledger.HashBytes([]byte(fmt.Sprintf("credential:validator-%d", validatorIndex))).String(),
				ExpiresAt:      timestamp.Add(365 * 24 * time.Hour).Unix(),
			},
			timestamp,
		)
		if err != nil {
			return nil, err
		}

		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func buildContractAuditAttestations(requestID string, timestamp time.Time) ([]ledger.Transaction, error) {
	transactions := make([]ledger.Transaction, 0, 10)

	for validatorIndex := 1; validatorIndex <= 10; validatorIndex++ {
		transaction, err := ledger.NewContractAuditAttestation(
			fmt.Sprintf("validator-%d", validatorIndex),
			requestID,
			true,
			ledger.HashBytes([]byte(fmt.Sprintf("report:%s:%d", requestID, validatorIndex))).String(),
			timestamp,
		)
		if err != nil {
			return nil, err
		}

		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func (service Service) LoadOrCreateDemoChain(now time.Time) (*ledger.Chain, error) {
	if !hasChainRepository(service.Chains) {
		return service.BuildDemoChain(now)
	}

	chain, err := service.Chains.Load()
	if err == nil {
		if err := chain.Validate(); err != nil {
			return nil, err
		}
		return chain, nil
	}

	if !errors.Is(err, ledger.ErrChainNotFound) {
		return nil, err
	}

	chain, err = service.BuildDemoChain(now)
	if err != nil {
		return nil, err
	}

	if err := service.Chains.Save(chain); err != nil {
		return nil, err
	}

	return chain, nil
}

func hasChainRepository(repository ledger.ChainRepository) bool {
	if repository == nil {
		return false
	}

	value := reflect.ValueOf(repository)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !value.IsNil()
	default:
		return true
	}
}
