package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Transaction struct {
	ID                        string                           `json:"id"`
	Type                      TransactionType                  `json:"type"`
	Source                    Address                          `json:"source_address"`
	Destination               Address                          `json:"destination_address"`
	Amount                    uint64                           `json:"amount"`
	Asset                     AssetSymbol                      `json:"asset"`
	Contract                  *ContractAction                  `json:"contract,omitempty"`
	AuditValidator            *AuditValidatorAction            `json:"audit_validator,omitempty"`
	AuditRequest              *AuditRequestAction              `json:"audit_request,omitempty"`
	AuditAttestation          *AuditAttestationAction          `json:"audit_attestation,omitempty"`
	AuditChallenge            *AuditChallengeAction            `json:"audit_challenge,omitempty"`
	AuditChallengeAttestation *AuditChallengeAttestationAction `json:"audit_challenge_attestation,omitempty"`
	Timestamp                 int64                            `json:"timestamp"`
}

type transactionPayload struct {
	Type                      TransactionType                   `json:"type"`
	Source                    string                            `json:"source_address"`
	Destination               string                            `json:"destination_address"`
	Amount                    uint64                            `json:"amount"`
	Asset                     string                            `json:"asset"`
	Contract                  *contractActionPayload            `json:"contract,omitempty"`
	AuditValidator            *auditValidatorPayload            `json:"audit_validator,omitempty"`
	AuditRequest              *auditRequestPayload              `json:"audit_request,omitempty"`
	AuditAttestation          *auditAttestationPayload          `json:"audit_attestation,omitempty"`
	AuditChallenge            *auditChallengePayload            `json:"audit_challenge,omitempty"`
	AuditChallengeAttestation *auditChallengeAttestationPayload `json:"audit_challenge_attestation,omitempty"`
	Timestamp                 int64                             `json:"timestamp"`
}

func NewTransfer(source string, destination string, amount uint64, asset string, timestamp time.Time) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	return newTransaction(
		TransactionTypeTransfer,
		NormalizeAddress(source),
		NormalizeAddress(destination),
		amount,
		assetSymbol,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func NewMint(destination string, amount uint64, asset string, timestamp time.Time) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	return newTransaction(
		TransactionTypeMint,
		NormalizeAddress(""),
		NormalizeAddress(destination),
		amount,
		assetSymbol,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func NewBurn(source string, amount uint64, asset string, timestamp time.Time) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return Transaction{}, err
	}

	return newTransaction(
		TransactionTypeBurn,
		NormalizeAddress(source),
		NormalizeAddress(""),
		amount,
		assetSymbol,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func newTransaction(
	transactionType TransactionType,
	source Address,
	destination Address,
	amount uint64,
	asset AssetSymbol,
	contract *ContractAction,
	auditValidator *AuditValidatorAction,
	auditRequest *AuditRequestAction,
	auditAttestation *AuditAttestationAction,
	auditChallenge *AuditChallengeAction,
	auditChallengeAttestation *AuditChallengeAttestationAction,
	timestamp time.Time,
) (Transaction, error) {
	transaction := Transaction{
		Type:                      transactionType,
		Source:                    source,
		Destination:               destination,
		Amount:                    amount,
		Asset:                     asset,
		Contract:                  cloneContractAction(contract),
		AuditValidator:            cloneAuditValidatorAction(auditValidator),
		AuditRequest:              cloneAuditRequestAction(auditRequest),
		AuditAttestation:          cloneAuditAttestationAction(auditAttestation),
		AuditChallenge:            cloneAuditChallengeAction(auditChallenge),
		AuditChallengeAttestation: cloneAuditChallengeAttestationAction(auditChallengeAttestation),
		Timestamp:                 timestamp.UTC().Unix(),
	}

	if err := transaction.Validate(); err != nil {
		return Transaction{}, err
	}

	hash, err := transaction.Hash()
	if err != nil {
		return Transaction{}, err
	}

	transaction.ID = hash.String()
	return transaction, nil
}

func (transaction Transaction) Validate() error {
	if !transaction.Type.IsValid() {
		return fmt.Errorf("invalid transaction type: %s", transaction.Type)
	}

	if err := transaction.Asset.Validate(); err != nil {
		return err
	}

	if transaction.Timestamp <= 0 {
		return errors.New("transaction timestamp is required")
	}

	switch transaction.Type {
	case TransactionTypeTransfer:
		if transaction.Amount == 0 {
			return errors.New("transfer amount must be greater than zero")
		}
		if transaction.Source.IsZero() {
			return errors.New("transfer source address is required")
		}
		if transaction.Destination.IsZero() {
			return errors.New("transfer destination address is required")
		}
		if transaction.Source == transaction.Destination {
			return errors.New("transfer source and destination must differ")
		}
		if err := transaction.ensureOnlyContractualAction(nil); err != nil {
			return err
		}
	case TransactionTypeMint:
		if transaction.Amount == 0 {
			return errors.New("mint amount must be greater than zero")
		}
		if transaction.Destination.IsZero() {
			return errors.New("mint destination address is required")
		}
		if err := transaction.ensureOnlyContractualAction(nil); err != nil {
			return err
		}
	case TransactionTypeBurn:
		if transaction.Amount == 0 {
			return errors.New("burn amount must be greater than zero")
		}
		if transaction.Source.IsZero() {
			return errors.New("burn source address is required")
		}
		if err := transaction.ensureOnlyContractualAction(nil); err != nil {
			return err
		}
	case TransactionTypeContractDeploy:
		if transaction.Source.IsZero() {
			return errors.New("contract deploy source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("contract deploy destination address must be empty")
		}
		if transaction.Contract == nil {
			return errors.New("contract deploy action is required")
		}
		if err := transaction.Contract.ValidateForDeploy(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyContractualAction(transaction.Contract); err != nil {
			return err
		}
	case TransactionTypeContractCall:
		if transaction.Source.IsZero() {
			return errors.New("contract call source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("contract call destination address must be empty")
		}
		if transaction.Amount != 0 {
			return errors.New("contract call amount must be zero")
		}
		if transaction.Contract == nil {
			return errors.New("contract call action is required")
		}
		if err := transaction.Contract.ValidateForCall(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyContractualAction(transaction.Contract); err != nil {
			return err
		}
	case TransactionTypeAuditValidatorRegister:
		if transaction.Source.IsZero() {
			return errors.New("audit validator source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("audit validator destination address must be empty")
		}
		if transaction.Amount == 0 {
			return errors.New("audit validator stake must be greater than zero")
		}
		if transaction.Asset.String() != auditRewardAsset {
			return fmt.Errorf("audit validator stake asset must be %s", auditRewardAsset)
		}
		if transaction.AuditValidator == nil {
			return errors.New("audit validator action is required")
		}
		if err := transaction.AuditValidator.Validate(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyAuditValidatorAction(); err != nil {
			return err
		}
	case TransactionTypeContractAuditRequest:
		if transaction.Source.IsZero() {
			return errors.New("contract audit request source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("contract audit request destination address must be empty")
		}
		if transaction.Amount == 0 {
			return errors.New("contract audit fee must be greater than zero")
		}
		if transaction.Asset.String() != auditRewardAsset {
			return fmt.Errorf("contract audit fee asset must be %s", auditRewardAsset)
		}
		if transaction.AuditRequest == nil {
			return errors.New("contract audit request action is required")
		}
		if err := transaction.AuditRequest.Validate(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyAuditRequestAction(); err != nil {
			return err
		}
	case TransactionTypeContractAuditAttestation:
		if transaction.Source.IsZero() {
			return errors.New("contract audit attestation source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("contract audit attestation destination address must be empty")
		}
		if transaction.Amount != 0 {
			return errors.New("contract audit attestation amount must be zero")
		}
		if transaction.Asset.String() != auditRewardAsset {
			return fmt.Errorf("contract audit attestation asset must be %s", auditRewardAsset)
		}
		if transaction.AuditAttestation == nil {
			return errors.New("contract audit attestation action is required")
		}
		if err := transaction.AuditAttestation.Validate(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyAuditAttestationAction(); err != nil {
			return err
		}
	case TransactionTypeContractAuditChallenge:
		if transaction.Source.IsZero() {
			return errors.New("contract audit challenge source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("contract audit challenge destination address must be empty")
		}
		if transaction.Amount == 0 {
			return errors.New("contract audit challenge fee must be greater than zero")
		}
		if transaction.Asset.String() != auditRewardAsset {
			return fmt.Errorf("contract audit challenge fee asset must be %s", auditRewardAsset)
		}
		if transaction.AuditChallenge == nil {
			return errors.New("contract audit challenge action is required")
		}
		if err := transaction.AuditChallenge.Validate(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyAuditChallengeAction(); err != nil {
			return err
		}
	case TransactionTypeContractAuditChallengeAttestation:
		if transaction.Source.IsZero() {
			return errors.New("contract audit challenge attestation source address is required")
		}
		if !transaction.Destination.IsZero() {
			return errors.New("contract audit challenge attestation destination address must be empty")
		}
		if transaction.Amount != 0 {
			return errors.New("contract audit challenge attestation amount must be zero")
		}
		if transaction.Asset.String() != auditRewardAsset {
			return fmt.Errorf("contract audit challenge attestation asset must be %s", auditRewardAsset)
		}
		if transaction.AuditChallengeAttestation == nil {
			return errors.New("contract audit challenge attestation action is required")
		}
		if err := transaction.AuditChallengeAttestation.Validate(); err != nil {
			return err
		}
		if err := transaction.ensureOnlyAuditChallengeAttestationAction(); err != nil {
			return err
		}
	}

	if transaction.ID != "" {
		hash, err := transaction.Hash()
		if err != nil {
			return err
		}
		if transaction.ID != hash.String() {
			return errors.New("transaction id does not match transaction payload")
		}
	}

	return nil
}

func (transaction Transaction) Hash() (Hash, error) {
	payload := transactionPayload{
		Type:                      transaction.Type,
		Source:                    transaction.Source.String(),
		Destination:               transaction.Destination.String(),
		Amount:                    transaction.Amount,
		Asset:                     transaction.Asset.String(),
		Contract:                  canonicalTransactionContract(transaction.Contract),
		AuditValidator:            canonicalTransactionAuditValidator(transaction.AuditValidator),
		AuditRequest:              canonicalTransactionAuditRequest(transaction.AuditRequest),
		AuditAttestation:          canonicalTransactionAuditAttestation(transaction.AuditAttestation),
		AuditChallenge:            canonicalTransactionAuditChallenge(transaction.AuditChallenge),
		AuditChallengeAttestation: canonicalTransactionAuditChallengeAttestation(transaction.AuditChallengeAttestation),
		Timestamp:                 transaction.Timestamp,
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return Hash{}, err
	}

	return HashBytes(encoded), nil
}

func cloneContractAction(action *ContractAction) *ContractAction {
	if action == nil {
		return nil
	}

	cloned := *action
	cloned.Params = append([]ContractArgument(nil), action.Params...)
	return &cloned
}

func canonicalTransactionContract(action *ContractAction) *contractActionPayload {
	if action == nil {
		return nil
	}

	payload := action.canonicalPayload()
	return &payload
}

func cloneAuditValidatorAction(action *AuditValidatorAction) *AuditValidatorAction {
	if action == nil {
		return nil
	}

	cloned := *action
	return &cloned
}

func cloneAuditRequestAction(action *AuditRequestAction) *AuditRequestAction {
	if action == nil {
		return nil
	}

	cloned := *action
	return &cloned
}

func cloneAuditAttestationAction(action *AuditAttestationAction) *AuditAttestationAction {
	if action == nil {
		return nil
	}

	cloned := *action
	return &cloned
}

func cloneAuditChallengeAction(action *AuditChallengeAction) *AuditChallengeAction {
	if action == nil {
		return nil
	}

	cloned := *action
	return &cloned
}

func cloneAuditChallengeAttestationAction(action *AuditChallengeAttestationAction) *AuditChallengeAttestationAction {
	if action == nil {
		return nil
	}

	cloned := *action
	return &cloned
}

func canonicalTransactionAuditValidator(action *AuditValidatorAction) *auditValidatorPayload {
	if action == nil {
		return nil
	}

	payload := action.canonicalPayload()
	return &payload
}

func canonicalTransactionAuditRequest(action *AuditRequestAction) *auditRequestPayload {
	if action == nil {
		return nil
	}

	payload := action.canonicalPayload()
	return &payload
}

func canonicalTransactionAuditAttestation(action *AuditAttestationAction) *auditAttestationPayload {
	if action == nil {
		return nil
	}

	payload := action.canonicalPayload()
	return &payload
}

func canonicalTransactionAuditChallenge(action *AuditChallengeAction) *auditChallengePayload {
	if action == nil {
		return nil
	}

	payload := action.canonicalPayload()
	return &payload
}

func canonicalTransactionAuditChallengeAttestation(action *AuditChallengeAttestationAction) *auditChallengeAttestationPayload {
	if action == nil {
		return nil
	}

	payload := action.canonicalPayload()
	return &payload
}

func (transaction Transaction) ensureOnlyContractualAction(expected *ContractAction) error {
	if expected == nil && transaction.Contract != nil {
		return errors.New("transaction must not define a contract action")
	}
	if transaction.AuditValidator != nil ||
		transaction.AuditRequest != nil ||
		transaction.AuditAttestation != nil ||
		transaction.AuditChallenge != nil ||
		transaction.AuditChallengeAttestation != nil {
		return errors.New("transaction must not define audit actions")
	}

	return nil
}

func (transaction Transaction) ensureOnlyAuditValidatorAction() error {
	if transaction.Contract != nil ||
		transaction.AuditRequest != nil ||
		transaction.AuditAttestation != nil ||
		transaction.AuditChallenge != nil ||
		transaction.AuditChallengeAttestation != nil {
		return errors.New("audit validator registration must not define unrelated actions")
	}

	return nil
}

func (transaction Transaction) ensureOnlyAuditRequestAction() error {
	if transaction.Contract != nil ||
		transaction.AuditValidator != nil ||
		transaction.AuditAttestation != nil ||
		transaction.AuditChallenge != nil ||
		transaction.AuditChallengeAttestation != nil {
		return errors.New("contract audit request must not define unrelated actions")
	}

	return nil
}

func (transaction Transaction) ensureOnlyAuditAttestationAction() error {
	if transaction.Contract != nil ||
		transaction.AuditValidator != nil ||
		transaction.AuditRequest != nil ||
		transaction.AuditChallenge != nil ||
		transaction.AuditChallengeAttestation != nil {
		return errors.New("contract audit attestation must not define unrelated actions")
	}

	return nil
}

func (transaction Transaction) ensureOnlyAuditChallengeAction() error {
	if transaction.Contract != nil ||
		transaction.AuditValidator != nil ||
		transaction.AuditRequest != nil ||
		transaction.AuditAttestation != nil ||
		transaction.AuditChallengeAttestation != nil {
		return errors.New("contract audit challenge must not define unrelated actions")
	}

	return nil
}

func (transaction Transaction) ensureOnlyAuditChallengeAttestationAction() error {
	if transaction.Contract != nil ||
		transaction.AuditValidator != nil ||
		transaction.AuditRequest != nil ||
		transaction.AuditAttestation != nil ||
		transaction.AuditChallenge != nil {
		return errors.New("contract audit challenge attestation must not define unrelated actions")
	}

	return nil
}
