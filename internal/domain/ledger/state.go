package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type stateSnapshot struct {
	balances          map[string]uint64
	contracts         map[string]Contract
	validators        map[string]ContractAuditValidator
	auditRequests     map[string]ContractAuditRequest
	auditChallenges   map[string]ContractAuditChallenge
	approvedTemplates map[string]ApprovedContractTemplate
}

type balanceRecord struct {
	Address Address     `json:"address"`
	Asset   AssetSymbol `json:"asset"`
	Amount  uint64      `json:"amount"`
}

type stateRootPayload struct {
	Balances          []balanceRecord            `json:"balances,omitempty"`
	Contracts         []Contract                 `json:"contracts,omitempty"`
	Validators        []ContractAuditValidator   `json:"validators,omitempty"`
	AuditRequests     []ContractAuditRequest     `json:"audit_requests,omitempty"`
	AuditChallenges   []ContractAuditChallenge   `json:"audit_challenges,omitempty"`
	ApprovedTemplates []ApprovedContractTemplate `json:"approved_templates,omitempty"`
}

type stateTransitionEngine struct {
	contracts smartContractEngine
	audits    contractAuditEngine
}

func newStateTransitionEngine() stateTransitionEngine {
	return stateTransitionEngine{
		contracts: newSmartContractEngine(),
		audits:    newContractAuditEngine(),
	}
}

func newStateSnapshot() *stateSnapshot {
	return &stateSnapshot{
		balances:          make(map[string]uint64),
		contracts:         make(map[string]Contract),
		validators:        make(map[string]ContractAuditValidator),
		auditRequests:     make(map[string]ContractAuditRequest),
		auditChallenges:   make(map[string]ContractAuditChallenge),
		approvedTemplates: make(map[string]ApprovedContractTemplate),
	}
}

func (state *stateSnapshot) clone() *stateSnapshot {
	if state == nil {
		return newStateSnapshot()
	}

	clonedBalances := make(map[string]uint64, len(state.balances))
	for key, value := range state.balances {
		clonedBalances[key] = value
	}

	clonedContracts := make(map[string]Contract, len(state.contracts))
	for key, contract := range state.contracts {
		clonedContracts[key] = contract.clone()
	}

	clonedValidators := make(map[string]ContractAuditValidator, len(state.validators))
	for key, validator := range state.validators {
		clonedValidators[key] = validator.clone()
	}

	clonedAuditRequests := make(map[string]ContractAuditRequest, len(state.auditRequests))
	for key, request := range state.auditRequests {
		clonedAuditRequests[key] = request.clone()
	}

	clonedAuditChallenges := make(map[string]ContractAuditChallenge, len(state.auditChallenges))
	for key, challenge := range state.auditChallenges {
		clonedAuditChallenges[key] = challenge.clone()
	}

	clonedApprovedTemplates := make(map[string]ApprovedContractTemplate, len(state.approvedTemplates))
	for key, template := range state.approvedTemplates {
		clonedApprovedTemplates[key] = template.clone()
	}

	return &stateSnapshot{
		balances:          clonedBalances,
		contracts:         clonedContracts,
		validators:        clonedValidators,
		auditRequests:     clonedAuditRequests,
		auditChallenges:   clonedAuditChallenges,
		approvedTemplates: clonedApprovedTemplates,
	}
}

func (engine stateTransitionEngine) Apply(base *stateSnapshot, transactions []Transaction) (*stateSnapshot, error) {
	state := base.clone()
	for _, transaction := range transactions {
		if err := transaction.Validate(); err != nil {
			return nil, err
		}
		if err := engine.applyTransaction(state, transaction); err != nil {
			return nil, fmt.Errorf("apply transaction %s: %w", transaction.ID, err)
		}
	}

	return state, nil
}

func (engine stateTransitionEngine) applyTransaction(state *stateSnapshot, transaction Transaction) error {
	switch transaction.Type {
	case TransactionTypeTransfer:
		if err := state.debitBalance(transaction.Source, transaction.Asset, transaction.Amount); err != nil {
			return err
		}
		state.creditBalance(transaction.Destination, transaction.Asset, transaction.Amount)
		return nil
	case TransactionTypeMint:
		state.creditBalance(transaction.Destination, transaction.Asset, transaction.Amount)
		return nil
	case TransactionTypeBurn:
		return state.debitBalance(transaction.Source, transaction.Asset, transaction.Amount)
	case TransactionTypeContractDeploy:
		return engine.contracts.Deploy(transaction, state)
	case TransactionTypeContractCall:
		return engine.contracts.Execute(transaction, state)
	case TransactionTypeAuditValidatorRegister:
		return engine.audits.RegisterValidator(transaction, state)
	case TransactionTypeContractAuditRequest:
		return engine.audits.OpenRequest(transaction, state)
	case TransactionTypeContractAuditAttestation:
		return engine.audits.Attest(transaction, state)
	case TransactionTypeContractAuditChallenge:
		return engine.audits.OpenChallenge(transaction, state)
	case TransactionTypeContractAuditChallengeAttestation:
		return engine.audits.AttestChallenge(transaction, state)
	default:
		return fmt.Errorf("unsupported transaction type: %s", transaction.Type)
	}
}

func (state *stateSnapshot) Root() (string, error) {
	payload := stateRootPayload{
		Balances:          state.balanceRecords(),
		Contracts:         state.contractRecords(),
		Validators:        state.validatorRecords(),
		AuditRequests:     state.auditRequestRecords(),
		AuditChallenges:   state.auditChallengeRecords(),
		ApprovedTemplates: state.approvedTemplateRecords(),
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	return HashBytes(encoded).String(), nil
}

func (state *stateSnapshot) BalanceOf(address Address, asset AssetSymbol) uint64 {
	if state == nil {
		return 0
	}

	return state.balances[balanceKey(address, asset)]
}

func (state *stateSnapshot) ContractByID(contractID string) (Contract, bool) {
	if state == nil {
		return Contract{}, false
	}

	contract, exists := state.contracts[normalizeContractIdentifier(contractID)]
	if !exists {
		return Contract{}, false
	}

	return contract.clone(), true
}

func (state *stateSnapshot) AuditValidatorByAddress(address Address) (ContractAuditValidator, bool) {
	if state == nil {
		return ContractAuditValidator{}, false
	}

	validator, exists := state.validators[address.String()]
	if !exists {
		return ContractAuditValidator{}, false
	}

	return validator.clone(), true
}

func (state *stateSnapshot) AuditRequestByID(requestID string) (ContractAuditRequest, bool) {
	if state == nil {
		return ContractAuditRequest{}, false
	}

	request, exists := state.auditRequests[normalizeDigestString(requestID)]
	if !exists {
		return ContractAuditRequest{}, false
	}

	return request.clone(), true
}

func (state *stateSnapshot) ApprovedTemplate(template string, templateHash string) (ApprovedContractTemplate, bool) {
	if state == nil {
		return ApprovedContractTemplate{}, false
	}

	approval, exists := state.approvedTemplates[normalizeApprovalKey(template, templateHash)]
	if !exists {
		return ApprovedContractTemplate{}, false
	}

	return approval.clone(), true
}

func (state *stateSnapshot) AuditChallengeByID(challengeID string) (ContractAuditChallenge, bool) {
	if state == nil {
		return ContractAuditChallenge{}, false
	}

	challenge, exists := state.auditChallenges[normalizeDigestString(challengeID)]
	if !exists {
		return ContractAuditChallenge{}, false
	}

	return challenge.clone(), true
}

func (state *stateSnapshot) creditBalance(address Address, asset AssetSymbol, amount uint64) {
	key := balanceKey(address, asset)
	state.balances[key] += amount
}

func (state *stateSnapshot) debitBalance(address Address, asset AssetSymbol, amount uint64) error {
	key := balanceKey(address, asset)
	currentBalance := state.balances[key]
	if currentBalance < amount {
		return fmt.Errorf(
			"insufficient %s balance for %s: have %d need %d",
			asset,
			address,
			currentBalance,
			amount,
		)
	}

	nextBalance := currentBalance - amount
	if nextBalance == 0 {
		delete(state.balances, key)
		return nil
	}

	state.balances[key] = nextBalance
	return nil
}

func (state *stateSnapshot) balanceRecords() []balanceRecord {
	records := make([]balanceRecord, 0, len(state.balances))
	for key, amount := range state.balances {
		address, asset, err := parseBalanceKey(key)
		if err != nil {
			continue
		}

		records = append(records, balanceRecord{
			Address: address,
			Asset:   asset,
			Amount:  amount,
		})
	}

	slices.SortFunc(records, func(left balanceRecord, right balanceRecord) int {
		if result := strings.Compare(left.Asset.String(), right.Asset.String()); result != 0 {
			return result
		}
		return strings.Compare(left.Address.String(), right.Address.String())
	})

	return records
}

func (state *stateSnapshot) contractRecords() []Contract {
	records := make([]Contract, 0, len(state.contracts))
	for _, contract := range state.contracts {
		clonedContract := contract.clone()
		slices.SortFunc(clonedContract.State, func(left ContractStateEntry, right ContractStateEntry) int {
			if result := strings.Compare(left.Key, right.Key); result != 0 {
				return result
			}
			return strings.Compare(left.Value, right.Value)
		})
		records = append(records, clonedContract)
	}

	slices.SortFunc(records, func(left Contract, right Contract) int {
		return strings.Compare(left.ID, right.ID)
	})

	return records
}

func (state *stateSnapshot) validatorRecords() []ContractAuditValidator {
	records := make([]ContractAuditValidator, 0, len(state.validators))
	for _, validator := range state.validators {
		records = append(records, validator.clone())
	}

	slices.SortFunc(records, func(left ContractAuditValidator, right ContractAuditValidator) int {
		return strings.Compare(left.Address.String(), right.Address.String())
	})

	return records
}

func (state *stateSnapshot) auditRequestRecords() []ContractAuditRequest {
	records := make([]ContractAuditRequest, 0, len(state.auditRequests))
	for _, request := range state.auditRequests {
		clonedRequest := request.clone()
		slices.SortFunc(clonedRequest.Attestations, func(left ContractAuditAttestation, right ContractAuditAttestation) int {
			return strings.Compare(left.Validator.String(), right.Validator.String())
		})
		records = append(records, clonedRequest)
	}

	slices.SortFunc(records, func(left ContractAuditRequest, right ContractAuditRequest) int {
		return strings.Compare(left.ID, right.ID)
	})

	return records
}

func (state *stateSnapshot) auditChallengeRecords() []ContractAuditChallenge {
	records := make([]ContractAuditChallenge, 0, len(state.auditChallenges))
	for _, challenge := range state.auditChallenges {
		clonedChallenge := challenge.clone()
		slices.SortFunc(clonedChallenge.Attestations, func(left ContractChallengeAttestation, right ContractChallengeAttestation) int {
			return strings.Compare(left.Validator.String(), right.Validator.String())
		})
		records = append(records, clonedChallenge)
	}

	slices.SortFunc(records, func(left ContractAuditChallenge, right ContractAuditChallenge) int {
		return strings.Compare(left.ID, right.ID)
	})

	return records
}

func (state *stateSnapshot) approvedTemplateRecords() []ApprovedContractTemplate {
	records := make([]ApprovedContractTemplate, 0, len(state.approvedTemplates))
	for _, template := range state.approvedTemplates {
		clonedTemplate := template.clone()
		slices.SortFunc(clonedTemplate.Approvers, func(left Address, right Address) int {
			return strings.Compare(left.String(), right.String())
		})
		records = append(records, clonedTemplate)
	}

	slices.SortFunc(records, func(left ApprovedContractTemplate, right ApprovedContractTemplate) int {
		if result := strings.Compare(left.Template, right.Template); result != 0 {
			return result
		}
		return strings.Compare(left.TemplateHash, right.TemplateHash)
	})

	return records
}

func (state *stateSnapshot) validatorAddressByKYCSubjectHash(subjectHash string) Address {
	normalizedSubjectHash := normalizeDigestString(subjectHash)
	for _, validator := range state.validators {
		if validator.KYC.SubjectHash == normalizedSubjectHash {
			return validator.Address
		}
	}

	return ""
}

func (state *stateSnapshot) validatorAddressByKYCCredentialHash(credentialHash string) Address {
	normalizedCredentialHash := normalizeDigestString(credentialHash)
	for _, validator := range state.validators {
		if validator.KYC.CredentialHash == normalizedCredentialHash {
			return validator.Address
		}
	}

	return ""
}

func (state *stateSnapshot) validatorAddressByDomain(domain string) Address {
	normalizedDomain := strings.TrimSpace(domain)
	for _, validator := range state.validators {
		if validator.Domain == normalizedDomain {
			return validator.Address
		}
	}

	return ""
}

func (state *stateSnapshot) eligibleAuditValidatorCount(timestamp int64) int {
	count := 0
	for _, validator := range state.validators {
		if validator.Stake < minContractAuditStake {
			continue
		}
		if !validator.KYC.isValidAt(timestamp) {
			continue
		}

		count++
	}

	return count
}

func (state *stateSnapshot) pendingChallengeIDByApprovalKey(template string, templateHash string) string {
	approvalKey := normalizeApprovalKey(template, templateHash)
	for _, challenge := range state.auditChallenges {
		if challenge.Status != ContractAuditChallengeStatusPending {
			continue
		}
		if normalizeApprovalKey(challenge.Template, challenge.TemplateHash) == approvalKey {
			return challenge.ID
		}
	}

	return ""
}

func (state *stateSnapshot) slashTemplateApprovers(approvers []Address, challenger Address, asset AssetSymbol) error {
	var totalSlashed uint64
	for _, approver := range approvers {
		validator, exists := state.validators[approver.String()]
		if !exists {
			continue
		}

		slashAmount := contractAuditSlashAmount
		if validator.Stake < slashAmount {
			slashAmount = validator.Stake
		}
		validator.Stake -= slashAmount
		state.validators[approver.String()] = validator
		totalSlashed += slashAmount
	}

	if totalSlashed > 0 {
		state.creditBalance(challenger, asset, totalSlashed)
	}

	return nil
}

func balanceKey(address Address, asset AssetSymbol) string {
	return asset.String() + "\x00" + address.String()
}

func parseBalanceKey(value string) (Address, AssetSymbol, error) {
	parts := strings.Split(value, "\x00")
	if len(parts) != 2 {
		return "", "", errors.New("invalid balance key")
	}

	asset, err := NewAssetSymbol(parts[0])
	if err != nil {
		return "", "", err
	}

	return NormalizeAddress(parts[1]), asset, nil
}
