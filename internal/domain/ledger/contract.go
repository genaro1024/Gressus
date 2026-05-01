package ledger

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	maxContractIdentifierLength = 64
	maxContractArguments        = 16
	maxContractValueLength      = 256
)

type ContractAction struct {
	ContractID   string             `json:"contract_id"`
	Template     string             `json:"template,omitempty"`
	TemplateHash string             `json:"template_hash,omitempty"`
	Method       string             `json:"method,omitempty"`
	Params       []ContractArgument `json:"params,omitempty"`
}

type ContractArgument struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Contract struct {
	ID           string               `json:"id"`
	Template     string               `json:"template"`
	TemplateHash string               `json:"template_hash"`
	Owner        Address              `json:"owner"`
	Asset        AssetSymbol          `json:"asset"`
	Balance      uint64               `json:"balance"`
	State        []ContractStateEntry `json:"state,omitempty"`
	CreatedAt    int64                `json:"created_at"`
}

type ContractStateEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type contractActionPayload struct {
	ContractID   string                    `json:"contract_id"`
	Template     string                    `json:"template,omitempty"`
	TemplateHash string                    `json:"template_hash,omitempty"`
	Method       string                    `json:"method,omitempty"`
	Params       []contractArgumentPayload `json:"params,omitempty"`
}

type contractArgumentPayload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func NewContractDeploy(
	source string,
	contractID string,
	template string,
	templateHash string,
	amount uint64,
	asset string,
	params []ContractArgument,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	action := &ContractAction{
		ContractID:   contractID,
		Template:     template,
		TemplateHash: templateHash,
		Params:       append([]ContractArgument(nil), params...),
	}

	return newTransaction(
		TransactionTypeContractDeploy,
		NormalizeAddress(source),
		NormalizeAddress(""),
		amount,
		assetSymbol,
		action,
		nil,
		nil,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func NewContractCall(
	source string,
	contractID string,
	method string,
	asset string,
	params []ContractArgument,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	action := &ContractAction{
		ContractID: contractID,
		Method:     method,
		Params:     append([]ContractArgument(nil), params...),
	}

	return newTransaction(
		TransactionTypeContractCall,
		NormalizeAddress(source),
		NormalizeAddress(""),
		0,
		assetSymbol,
		action,
		nil,
		nil,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func (action ContractAction) ValidateForDeploy() error {
	return action.validate(true)
}

func (action ContractAction) ValidateForCall() error {
	return action.validate(false)
}

func (action ContractAction) canonicalPayload() contractActionPayload {
	params := canonicalContractArguments(action.Params)
	payload := contractActionPayload{
		ContractID:   normalizeContractIdentifier(action.ContractID),
		Template:     normalizeContractIdentifier(action.Template),
		TemplateHash: normalizeDigestString(action.TemplateHash),
		Method:       normalizeContractIdentifier(action.Method),
	}

	if len(params) > 0 {
		payload.Params = make([]contractArgumentPayload, 0, len(params))
		for _, param := range params {
			payload.Params = append(payload.Params, contractArgumentPayload{
				Key:   normalizeContractIdentifier(param.Key),
				Value: strings.TrimSpace(param.Value),
			})
		}
	}

	return payload
}

func normalizeContractIdentifier(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func canonicalContractArguments(params []ContractArgument) []ContractArgument {
	normalized := make([]ContractArgument, 0, len(params))
	for _, param := range params {
		normalized = append(normalized, ContractArgument{
			Key:   normalizeContractIdentifier(param.Key),
			Value: strings.TrimSpace(param.Value),
		})
	}

	slices.SortFunc(normalized, func(left ContractArgument, right ContractArgument) int {
		if result := strings.Compare(left.Key, right.Key); result != 0 {
			return result
		}
		return strings.Compare(left.Value, right.Value)
	})

	return normalized
}

func (action ContractAction) validate(forDeploy bool) error {
	contractID := normalizeContractIdentifier(action.ContractID)
	if err := validateContractIdentifier(contractID, "contract id"); err != nil {
		return err
	}

	if forDeploy {
		template := normalizeContractIdentifier(action.Template)
		if err := validateContractIdentifier(template, "contract template"); err != nil {
			return err
		}
		if err := validateDigestString(action.TemplateHash, "contract template hash"); err != nil {
			return err
		}
		if strings.TrimSpace(action.Method) != "" {
			return errors.New("contract deploy action must not define a method")
		}
	} else {
		method := normalizeContractIdentifier(action.Method)
		if err := validateContractIdentifier(method, "contract method"); err != nil {
			return err
		}
		if strings.TrimSpace(action.Template) != "" {
			return errors.New("contract call action must not define a template")
		}
		if strings.TrimSpace(action.TemplateHash) != "" {
			return errors.New("contract call action must not define a template hash")
		}
	}

	if len(action.Params) > maxContractArguments {
		return fmt.Errorf("contract action exceeds maximum parameter count of %d", maxContractArguments)
	}

	seen := make(map[string]struct{}, len(action.Params))
	for _, param := range action.Params {
		key := normalizeContractIdentifier(param.Key)
		if err := validateContractIdentifier(key, "contract parameter key"); err != nil {
			return err
		}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate contract parameter key: %s", key)
		}
		seen[key] = struct{}{}

		if len(strings.TrimSpace(param.Value)) > maxContractValueLength {
			return fmt.Errorf("contract parameter %s exceeds maximum value length of %d", key, maxContractValueLength)
		}
	}

	return nil
}

func validateContractIdentifier(value string, field string) error {
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) > maxContractIdentifierLength {
		return fmt.Errorf("%s exceeds maximum length of %d", field, maxContractIdentifierLength)
	}

	for index, character := range value {
		isLetter := character >= 'a' && character <= 'z'
		isDigit := character >= '0' && character <= '9'
		isSeparator := character == '-' || character == '_'

		if !isLetter && !isDigit && !isSeparator {
			return fmt.Errorf("%s contains an invalid character: %q", field, character)
		}
		if index == 0 && !isLetter && !isDigit {
			return fmt.Errorf("%s must start with a letter or digit", field)
		}
	}

	return nil
}

func (contract Contract) clone() Contract {
	clonedState := make([]ContractStateEntry, len(contract.State))
	copy(clonedState, contract.State)

	return Contract{
		ID:           contract.ID,
		Template:     contract.Template,
		TemplateHash: contract.TemplateHash,
		Owner:        contract.Owner,
		Asset:        contract.Asset,
		Balance:      contract.Balance,
		State:        clonedState,
		CreatedAt:    contract.CreatedAt,
	}
}

func (contract Contract) StateValue(key string) string {
	normalizedKey := normalizeContractIdentifier(key)
	for _, entry := range contract.State {
		if normalizeContractIdentifier(entry.Key) == normalizedKey {
			return entry.Value
		}
	}

	return ""
}

func (contract *Contract) SetState(key string, value string) error {
	normalizedKey := normalizeContractIdentifier(key)
	if err := validateContractIdentifier(normalizedKey, "contract state key"); err != nil {
		return err
	}

	normalizedValue := strings.TrimSpace(value)
	if len(normalizedValue) > maxContractValueLength {
		return fmt.Errorf("contract state value exceeds maximum length of %d", maxContractValueLength)
	}

	for index := range contract.State {
		if normalizeContractIdentifier(contract.State[index].Key) == normalizedKey {
			if normalizedValue == "" {
				contract.State = append(contract.State[:index], contract.State[index+1:]...)
				return nil
			}

			contract.State[index] = ContractStateEntry{
				Key:   normalizedKey,
				Value: normalizedValue,
			}
			return nil
		}
	}

	if normalizedValue == "" {
		return nil
	}

	contract.State = append(contract.State, ContractStateEntry{
		Key:   normalizedKey,
		Value: normalizedValue,
	})
	slices.SortFunc(contract.State, func(left ContractStateEntry, right ContractStateEntry) int {
		if result := strings.Compare(left.Key, right.Key); result != 0 {
			return result
		}
		return strings.Compare(left.Value, right.Value)
	})

	return nil
}

type contractTemplateHandler interface {
	Deploy(contract *Contract, params []ContractArgument) error
	Execute(runtime *contractRuntime, method string, params []ContractArgument) error
}

type contractRuntime struct {
	state    *stateSnapshot
	contract *Contract
	caller   Address
}

func (runtime *contractRuntime) Caller() Address {
	return runtime.caller
}

func (runtime *contractRuntime) Owner() Address {
	return runtime.contract.Owner
}

func (runtime *contractRuntime) Asset() AssetSymbol {
	return runtime.contract.Asset
}

func (runtime *contractRuntime) Balance() uint64 {
	return runtime.contract.Balance
}

func (runtime *contractRuntime) StateValue(key string) string {
	return runtime.contract.StateValue(key)
}

func (runtime *contractRuntime) SetState(key string, value string) error {
	return runtime.contract.SetState(key, value)
}

func (runtime *contractRuntime) Transfer(amount uint64, destination Address) error {
	if amount == 0 {
		return errors.New("contract transfer amount must be greater than zero")
	}
	if destination.IsZero() {
		return errors.New("contract transfer destination is required")
	}
	if runtime.contract.Balance < amount {
		return errors.New("contract balance is insufficient")
	}

	runtime.contract.Balance -= amount
	runtime.state.creditBalance(destination, runtime.contract.Asset, amount)
	return nil
}

func (runtime *contractRuntime) TransferAll(destination Address) error {
	if runtime.contract.Balance == 0 {
		return errors.New("contract balance is empty")
	}

	return runtime.Transfer(runtime.contract.Balance, destination)
}

type smartContractEngine struct {
	handlers map[string]contractTemplateHandler
}

func newSmartContractEngine() smartContractEngine {
	return smartContractEngine{
		handlers: map[string]contractTemplateHandler{
			"escrow": escrowContractHandler{},
		},
	}
}

func (engine smartContractEngine) Deploy(transaction Transaction, state *stateSnapshot) error {
	if transaction.Contract == nil {
		return errors.New("contract deploy transaction is missing contract action")
	}

	action := transaction.Contract.canonicalPayload()
	if _, exists := state.contracts[action.ContractID]; exists {
		return fmt.Errorf("contract already exists: %s", action.ContractID)
	}

	handler, exists := engine.handlers[action.Template]
	if !exists {
		return fmt.Errorf("unsupported contract template: %s", action.Template)
	}
	approval, exists := state.approvedTemplates[normalizeApprovalKey(action.Template, action.TemplateHash)]
	if !exists {
		return fmt.Errorf("contract template is not audit-approved: %s", action.Template)
	}
	if approval.Revoked {
		return fmt.Errorf("contract template approval is revoked: %s", action.Template)
	}

	if transaction.Amount > 0 {
		if err := state.debitBalance(transaction.Source, transaction.Asset, transaction.Amount); err != nil {
			return err
		}
	}

	contract := Contract{
		ID:           action.ContractID,
		Template:     action.Template,
		TemplateHash: action.TemplateHash,
		Owner:        transaction.Source,
		Asset:        transaction.Asset,
		Balance:      transaction.Amount,
		CreatedAt:    transaction.Timestamp,
	}

	if err := handler.Deploy(&contract, transaction.Contract.Params); err != nil {
		return err
	}

	state.contracts[contract.ID] = contract
	return nil
}

func (engine smartContractEngine) Execute(transaction Transaction, state *stateSnapshot) error {
	if transaction.Contract == nil {
		return errors.New("contract call transaction is missing contract action")
	}

	action := transaction.Contract.canonicalPayload()
	contract, exists := state.contracts[action.ContractID]
	if !exists {
		return fmt.Errorf("contract not found: %s", action.ContractID)
	}

	if contract.Asset != transaction.Asset {
		return fmt.Errorf("contract asset mismatch: expected %s, got %s", contract.Asset, transaction.Asset)
	}

	handler, exists := engine.handlers[contract.Template]
	if !exists {
		return fmt.Errorf("unsupported contract template: %s", contract.Template)
	}

	runtime := &contractRuntime{
		state:    state,
		contract: &contract,
		caller:   transaction.Source,
	}
	if err := handler.Execute(runtime, action.Method, transaction.Contract.Params); err != nil {
		return err
	}

	state.contracts[contract.ID] = contract
	return nil
}

type escrowContractHandler struct{}

func (escrowContractHandler) Deploy(contract *Contract, params []ContractArgument) error {
	beneficiary := NormalizeAddress(contractParameter(params, "beneficiary"))
	if beneficiary.IsZero() {
		return errors.New("escrow beneficiary is required")
	}

	if err := contract.SetState("beneficiary", beneficiary.String()); err != nil {
		return err
	}
	if err := contract.SetState("status", "open"); err != nil {
		return err
	}

	arbiter := NormalizeAddress(contractParameter(params, "arbiter"))
	if arbiter.IsZero() {
		return nil
	}

	return contract.SetState("arbiter", arbiter.String())
}

func (escrowContractHandler) Execute(runtime *contractRuntime, method string, params []ContractArgument) error {
	if len(params) > 0 {
		return errors.New("escrow methods do not accept call parameters")
	}

	switch normalizeContractIdentifier(method) {
	case "release":
		return executeEscrowRelease(runtime)
	case "refund":
		return executeEscrowRefund(runtime)
	default:
		return fmt.Errorf("unsupported escrow method: %s", method)
	}
}

func executeEscrowRelease(runtime *contractRuntime) error {
	if err := validateEscrowCaller(runtime); err != nil {
		return err
	}
	if runtime.StateValue("status") != "open" {
		return errors.New("escrow is not open")
	}

	beneficiary := NormalizeAddress(runtime.StateValue("beneficiary"))
	if beneficiary.IsZero() {
		return errors.New("escrow beneficiary is missing")
	}

	if err := runtime.TransferAll(beneficiary); err != nil {
		return err
	}

	return runtime.SetState("status", "released")
}

func executeEscrowRefund(runtime *contractRuntime) error {
	if err := validateEscrowCaller(runtime); err != nil {
		return err
	}
	if runtime.StateValue("status") != "open" {
		return errors.New("escrow is not open")
	}

	if err := runtime.TransferAll(runtime.Owner()); err != nil {
		return err
	}

	return runtime.SetState("status", "refunded")
}

func validateEscrowCaller(runtime *contractRuntime) error {
	caller := runtime.Caller()
	if caller == runtime.Owner() {
		return nil
	}

	arbiter := NormalizeAddress(runtime.StateValue("arbiter"))
	if !arbiter.IsZero() && caller == arbiter {
		return nil
	}

	return errors.New("caller is not authorized for escrow contract")
}

func contractParameter(params []ContractArgument, key string) string {
	normalizedKey := normalizeContractIdentifier(key)
	for _, param := range params {
		if normalizeContractIdentifier(param.Key) == normalizedKey {
			return strings.TrimSpace(param.Value)
		}
	}

	return ""
}
