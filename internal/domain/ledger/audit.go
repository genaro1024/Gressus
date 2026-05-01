package ledger

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	requiredContractAuditApprovals            = 10
	requiredContractChallengeApprovals        = 10
	minContractAuditStake                     = 10_000
	contractAuditSlashAmount           uint64 = 1_000
	auditRewardAsset                          = "GRS"
	maxAuditDomainLength                      = 255
	maxKYCProviderLength                      = 64
)

type AuditValidatorAction struct {
	Domain string   `json:"domain"`
	KYC    KYCProof `json:"kyc"`
}

type AuditRequestAction struct {
	Template      string `json:"template"`
	TemplateHash  string `json:"template_hash"`
	PolicyVersion string `json:"policy_version"`
}

type AuditAttestationAction struct {
	RequestID  string `json:"request_id"`
	Approved   bool   `json:"approved"`
	ReportHash string `json:"report_hash"`
}

type AuditChallengeAction struct {
	Template     string `json:"template"`
	TemplateHash string `json:"template_hash"`
	EvidenceHash string `json:"evidence_hash"`
}

type AuditChallengeAttestationAction struct {
	ChallengeID string `json:"challenge_id"`
	Approved    bool   `json:"approved"`
	ReportHash  string `json:"report_hash"`
}

type KYCProof struct {
	Provider       string `json:"provider"`
	SubjectHash    string `json:"subject_hash"`
	CredentialHash string `json:"credential_hash"`
	ExpiresAt      int64  `json:"expires_at"`
}

type ContractAuditValidator struct {
	Address      Address  `json:"address"`
	Domain       string   `json:"domain"`
	KYC          KYCProof `json:"kyc"`
	Stake        uint64   `json:"stake"`
	RegisteredAt int64    `json:"registered_at"`
}

type ContractAuditRequest struct {
	ID            string                     `json:"id"`
	Requester     Address                    `json:"requester"`
	Template      string                     `json:"template"`
	TemplateHash  string                     `json:"template_hash"`
	PolicyVersion string                     `json:"policy_version"`
	Fee           uint64                     `json:"fee"`
	Asset         AssetSymbol                `json:"asset"`
	Status        ContractAuditRequestStatus `json:"status"`
	Approvals     int                        `json:"approvals"`
	Rejections    int                        `json:"rejections"`
	Attestations  []ContractAuditAttestation `json:"attestations,omitempty"`
	CreatedAt     int64                      `json:"created_at"`
}

type ContractAuditAttestation struct {
	Validator  Address `json:"validator"`
	Approved   bool    `json:"approved"`
	ReportHash string  `json:"report_hash"`
	Timestamp  int64   `json:"timestamp"`
}

type ApprovedContractTemplate struct {
	Template      string    `json:"template"`
	TemplateHash  string    `json:"template_hash"`
	PolicyVersion string    `json:"policy_version"`
	RequestID     string    `json:"request_id"`
	ApprovedAt    int64     `json:"approved_at"`
	Approvers     []Address `json:"approvers,omitempty"`
	Revoked       bool      `json:"revoked"`
	RevokedAt     int64     `json:"revoked_at,omitempty"`
	RevokedBy     string    `json:"revoked_by,omitempty"`
}

type ContractAuditChallenge struct {
	ID           string                         `json:"id"`
	Challenger   Address                        `json:"challenger"`
	Template     string                         `json:"template"`
	TemplateHash string                         `json:"template_hash"`
	EvidenceHash string                         `json:"evidence_hash"`
	Fee          uint64                         `json:"fee"`
	Asset        AssetSymbol                    `json:"asset"`
	Status       ContractAuditChallengeStatus   `json:"status"`
	Approvals    int                            `json:"approvals"`
	Rejections   int                            `json:"rejections"`
	Attestations []ContractChallengeAttestation `json:"attestations,omitempty"`
	CreatedAt    int64                          `json:"created_at"`
}

type ContractChallengeAttestation struct {
	Validator  Address `json:"validator"`
	Approved   bool    `json:"approved"`
	ReportHash string  `json:"report_hash"`
	Timestamp  int64   `json:"timestamp"`
}

type ContractAuditRequestStatus string

const (
	ContractAuditRequestStatusPending  ContractAuditRequestStatus = "pending"
	ContractAuditRequestStatusApproved ContractAuditRequestStatus = "approved"
	ContractAuditRequestStatusRejected ContractAuditRequestStatus = "rejected"
)

type ContractAuditChallengeStatus string

const (
	ContractAuditChallengeStatusPending   ContractAuditChallengeStatus = "pending"
	ContractAuditChallengeStatusSustained ContractAuditChallengeStatus = "sustained"
	ContractAuditChallengeStatusRejected  ContractAuditChallengeStatus = "rejected"
)

type auditValidatorPayload struct {
	Domain string          `json:"domain"`
	KYC    kycProofPayload `json:"kyc"`
}

type auditRequestPayload struct {
	Template      string `json:"template"`
	TemplateHash  string `json:"template_hash"`
	PolicyVersion string `json:"policy_version"`
}

type auditAttestationPayload struct {
	RequestID  string `json:"request_id"`
	Approved   bool   `json:"approved"`
	ReportHash string `json:"report_hash"`
}

type auditChallengePayload struct {
	Template     string `json:"template"`
	TemplateHash string `json:"template_hash"`
	EvidenceHash string `json:"evidence_hash"`
}

type auditChallengeAttestationPayload struct {
	ChallengeID string `json:"challenge_id"`
	Approved    bool   `json:"approved"`
	ReportHash  string `json:"report_hash"`
}

type kycProofPayload struct {
	Provider       string `json:"provider"`
	SubjectHash    string `json:"subject_hash"`
	CredentialHash string `json:"credential_hash"`
	ExpiresAt      int64  `json:"expires_at"`
}

func NewAuditValidatorRegister(
	source string,
	stake uint64,
	domain string,
	kyc KYCProof,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(auditRewardAsset)
	if err != nil {
		return Transaction{}, err
	}

	action := &AuditValidatorAction{
		Domain: domain,
		KYC:    kyc,
	}

	return newTransaction(
		TransactionTypeAuditValidatorRegister,
		NormalizeAddress(source),
		NormalizeAddress(""),
		stake,
		assetSymbol,
		nil,
		action,
		nil,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func NewContractAuditRequest(
	source string,
	template string,
	templateHash string,
	policyVersion string,
	fee uint64,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(auditRewardAsset)
	if err != nil {
		return Transaction{}, err
	}

	action := &AuditRequestAction{
		Template:      template,
		TemplateHash:  templateHash,
		PolicyVersion: policyVersion,
	}

	return newTransaction(
		TransactionTypeContractAuditRequest,
		NormalizeAddress(source),
		NormalizeAddress(""),
		fee,
		assetSymbol,
		nil,
		nil,
		action,
		nil,
		nil,
		nil,
		timestamp,
	)
}

func NewContractAuditAttestation(
	source string,
	requestID string,
	approved bool,
	reportHash string,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(auditRewardAsset)
	if err != nil {
		return Transaction{}, err
	}

	action := &AuditAttestationAction{
		RequestID:  requestID,
		Approved:   approved,
		ReportHash: reportHash,
	}

	return newTransaction(
		TransactionTypeContractAuditAttestation,
		NormalizeAddress(source),
		NormalizeAddress(""),
		0,
		assetSymbol,
		nil,
		nil,
		nil,
		action,
		nil,
		nil,
		timestamp,
	)
}

func NewContractAuditChallenge(
	source string,
	template string,
	templateHash string,
	evidenceHash string,
	fee uint64,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(auditRewardAsset)
	if err != nil {
		return Transaction{}, err
	}

	action := &AuditChallengeAction{
		Template:     template,
		TemplateHash: templateHash,
		EvidenceHash: evidenceHash,
	}

	return newTransaction(
		TransactionTypeContractAuditChallenge,
		NormalizeAddress(source),
		NormalizeAddress(""),
		fee,
		assetSymbol,
		nil,
		nil,
		nil,
		nil,
		action,
		nil,
		timestamp,
	)
}

func NewContractAuditChallengeAttestation(
	source string,
	challengeID string,
	approved bool,
	reportHash string,
	timestamp time.Time,
) (Transaction, error) {
	assetSymbol, err := NewAssetSymbol(auditRewardAsset)
	if err != nil {
		return Transaction{}, err
	}

	action := &AuditChallengeAttestationAction{
		ChallengeID: challengeID,
		Approved:    approved,
		ReportHash:  reportHash,
	}

	return newTransaction(
		TransactionTypeContractAuditChallengeAttestation,
		NormalizeAddress(source),
		NormalizeAddress(""),
		0,
		assetSymbol,
		nil,
		nil,
		nil,
		nil,
		nil,
		action,
		timestamp,
	)
}

func (action AuditValidatorAction) Validate() error {
	domain := strings.TrimSpace(action.Domain)
	if domain == "" {
		return errors.New("audit validator domain is required")
	}
	if len(domain) > maxAuditDomainLength {
		return fmt.Errorf("audit validator domain exceeds maximum length of %d", maxAuditDomainLength)
	}
	if !strings.HasPrefix(strings.ToLower(domain), "https://") {
		return errors.New("audit validator domain must use https")
	}

	return action.KYC.Validate()
}

func (action AuditRequestAction) Validate() error {
	template := normalizeContractIdentifier(action.Template)
	if err := validateContractIdentifier(template, "audit request template"); err != nil {
		return err
	}
	if err := validateDigestString(action.TemplateHash, "audit request template hash"); err != nil {
		return err
	}

	policyVersion := normalizeContractIdentifier(action.PolicyVersion)
	return validateContractIdentifier(policyVersion, "audit request policy version")
}

func (action AuditAttestationAction) Validate() error {
	if err := validateDigestString(action.RequestID, "audit attestation request id"); err != nil {
		return err
	}

	return validateDigestString(action.ReportHash, "audit attestation report hash")
}

func (action AuditChallengeAction) Validate() error {
	template := normalizeContractIdentifier(action.Template)
	if err := validateContractIdentifier(template, "audit challenge template"); err != nil {
		return err
	}
	if err := validateDigestString(action.TemplateHash, "audit challenge template hash"); err != nil {
		return err
	}

	return validateDigestString(action.EvidenceHash, "audit challenge evidence hash")
}

func (action AuditChallengeAttestationAction) Validate() error {
	if err := validateDigestString(action.ChallengeID, "audit challenge id"); err != nil {
		return err
	}

	return validateDigestString(action.ReportHash, "audit challenge report hash")
}

func (proof KYCProof) Validate() error {
	provider := normalizeContractIdentifier(proof.Provider)
	if provider == "" {
		return errors.New("kyc provider is required")
	}
	if len(provider) > maxKYCProviderLength {
		return fmt.Errorf("kyc provider exceeds maximum length of %d", maxKYCProviderLength)
	}
	if err := validateContractIdentifier(provider, "kyc provider"); err != nil {
		return err
	}
	if err := validateDigestString(proof.SubjectHash, "kyc subject hash"); err != nil {
		return err
	}
	if err := validateDigestString(proof.CredentialHash, "kyc credential hash"); err != nil {
		return err
	}
	if proof.ExpiresAt <= 0 {
		return errors.New("kyc expiration timestamp is required")
	}

	return nil
}

func (action AuditValidatorAction) canonicalPayload() auditValidatorPayload {
	return auditValidatorPayload{
		Domain: strings.TrimSpace(action.Domain),
		KYC:    action.KYC.canonicalPayload(),
	}
}

func (action AuditRequestAction) canonicalPayload() auditRequestPayload {
	return auditRequestPayload{
		Template:      normalizeContractIdentifier(action.Template),
		TemplateHash:  normalizeDigestString(action.TemplateHash),
		PolicyVersion: normalizeContractIdentifier(action.PolicyVersion),
	}
}

func (action AuditAttestationAction) canonicalPayload() auditAttestationPayload {
	return auditAttestationPayload{
		RequestID:  normalizeDigestString(action.RequestID),
		Approved:   action.Approved,
		ReportHash: normalizeDigestString(action.ReportHash),
	}
}

func (action AuditChallengeAction) canonicalPayload() auditChallengePayload {
	return auditChallengePayload{
		Template:     normalizeContractIdentifier(action.Template),
		TemplateHash: normalizeDigestString(action.TemplateHash),
		EvidenceHash: normalizeDigestString(action.EvidenceHash),
	}
}

func (action AuditChallengeAttestationAction) canonicalPayload() auditChallengeAttestationPayload {
	return auditChallengeAttestationPayload{
		ChallengeID: normalizeDigestString(action.ChallengeID),
		Approved:    action.Approved,
		ReportHash:  normalizeDigestString(action.ReportHash),
	}
}

func (proof KYCProof) canonicalPayload() kycProofPayload {
	return kycProofPayload{
		Provider:       normalizeContractIdentifier(proof.Provider),
		SubjectHash:    normalizeDigestString(proof.SubjectHash),
		CredentialHash: normalizeDigestString(proof.CredentialHash),
		ExpiresAt:      proof.ExpiresAt,
	}
}

func normalizeDigestString(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func validateDigestString(value string, field string) error {
	normalized := normalizeDigestString(value)
	if len(normalized) != 64 {
		return fmt.Errorf("%s must be a 64-character hex digest", field)
	}

	for _, character := range normalized {
		isDigit := character >= '0' && character <= '9'
		isHexLetter := character >= 'a' && character <= 'f'
		if !isDigit && !isHexLetter {
			return fmt.Errorf("%s contains an invalid character: %q", field, character)
		}
	}

	return nil
}

func (validator ContractAuditValidator) clone() ContractAuditValidator {
	return ContractAuditValidator{
		Address:      validator.Address,
		Domain:       validator.Domain,
		KYC:          validator.KYC.clone(),
		Stake:        validator.Stake,
		RegisteredAt: validator.RegisteredAt,
	}
}

func (proof KYCProof) clone() KYCProof {
	return KYCProof{
		Provider:       proof.Provider,
		SubjectHash:    proof.SubjectHash,
		CredentialHash: proof.CredentialHash,
		ExpiresAt:      proof.ExpiresAt,
	}
}

func (request ContractAuditRequest) clone() ContractAuditRequest {
	clonedAttestations := make([]ContractAuditAttestation, len(request.Attestations))
	copy(clonedAttestations, request.Attestations)

	return ContractAuditRequest{
		ID:            request.ID,
		Requester:     request.Requester,
		Template:      request.Template,
		TemplateHash:  request.TemplateHash,
		PolicyVersion: request.PolicyVersion,
		Fee:           request.Fee,
		Asset:         request.Asset,
		Status:        request.Status,
		Approvals:     request.Approvals,
		Rejections:    request.Rejections,
		Attestations:  clonedAttestations,
		CreatedAt:     request.CreatedAt,
	}
}

func (template ApprovedContractTemplate) clone() ApprovedContractTemplate {
	clonedApprovers := make([]Address, len(template.Approvers))
	copy(clonedApprovers, template.Approvers)

	return ApprovedContractTemplate{
		Template:      template.Template,
		TemplateHash:  template.TemplateHash,
		PolicyVersion: template.PolicyVersion,
		RequestID:     template.RequestID,
		ApprovedAt:    template.ApprovedAt,
		Approvers:     clonedApprovers,
		Revoked:       template.Revoked,
		RevokedAt:     template.RevokedAt,
		RevokedBy:     template.RevokedBy,
	}
}

func (challenge ContractAuditChallenge) clone() ContractAuditChallenge {
	clonedAttestations := make([]ContractChallengeAttestation, len(challenge.Attestations))
	copy(clonedAttestations, challenge.Attestations)

	return ContractAuditChallenge{
		ID:           challenge.ID,
		Challenger:   challenge.Challenger,
		Template:     challenge.Template,
		TemplateHash: challenge.TemplateHash,
		EvidenceHash: challenge.EvidenceHash,
		Fee:          challenge.Fee,
		Asset:        challenge.Asset,
		Status:       challenge.Status,
		Approvals:    challenge.Approvals,
		Rejections:   challenge.Rejections,
		Attestations: clonedAttestations,
		CreatedAt:    challenge.CreatedAt,
	}
}

func normalizeApprovalKey(template string, templateHash string) string {
	return normalizeContractIdentifier(template) + "\x00" + normalizeDigestString(templateHash)
}

func (proof KYCProof) isValidAt(timestamp int64) bool {
	return proof.ExpiresAt >= timestamp
}

type contractAuditEngine struct{}

func newContractAuditEngine() contractAuditEngine {
	return contractAuditEngine{}
}

func (engine contractAuditEngine) RegisterValidator(transaction Transaction, state *stateSnapshot) error {
	if transaction.AuditValidator == nil {
		return errors.New("audit validator registration is missing validator action")
	}

	action := transaction.AuditValidator.canonicalPayload()
	if transaction.Amount < minContractAuditStake {
		return fmt.Errorf("audit validator stake must be at least %d %s", minContractAuditStake, auditRewardAsset)
	}
	if action.KYC.ExpiresAt < transaction.Timestamp {
		return errors.New("audit validator kyc credential is expired")
	}
	if _, exists := state.validators[transaction.Source.String()]; exists {
		return fmt.Errorf("audit validator already exists: %s", transaction.Source)
	}
	if existingAddress := state.validatorAddressByKYCSubjectHash(action.KYC.SubjectHash); existingAddress != "" {
		return fmt.Errorf("audit validator kyc subject hash already registered by %s", existingAddress)
	}
	if existingAddress := state.validatorAddressByKYCCredentialHash(action.KYC.CredentialHash); existingAddress != "" {
		return fmt.Errorf("audit validator kyc credential hash already registered by %s", existingAddress)
	}
	if existingAddress := state.validatorAddressByDomain(action.Domain); existingAddress != "" {
		return fmt.Errorf("audit validator domain already registered by %s", existingAddress)
	}
	if err := state.debitBalance(transaction.Source, transaction.Asset, transaction.Amount); err != nil {
		return err
	}

	state.validators[transaction.Source.String()] = ContractAuditValidator{
		Address: transaction.Source,
		Domain:  action.Domain,
		KYC: KYCProof{
			Provider:       action.KYC.Provider,
			SubjectHash:    action.KYC.SubjectHash,
			CredentialHash: action.KYC.CredentialHash,
			ExpiresAt:      action.KYC.ExpiresAt,
		},
		Stake:        transaction.Amount,
		RegisteredAt: transaction.Timestamp,
	}

	return nil
}

func (engine contractAuditEngine) OpenRequest(transaction Transaction, state *stateSnapshot) error {
	if transaction.AuditRequest == nil {
		return errors.New("contract audit request is missing request action")
	}

	action := transaction.AuditRequest.canonicalPayload()
	if transaction.Amount < requiredContractAuditApprovals {
		return fmt.Errorf("contract audit fee must be at least %d %s", requiredContractAuditApprovals, auditRewardAsset)
	}
	if approval, exists := state.approvedTemplates[normalizeApprovalKey(action.Template, action.TemplateHash)]; exists && !approval.Revoked {
		return fmt.Errorf("contract template already approved: %s", action.Template)
	}
	if _, exists := state.auditRequests[transaction.ID]; exists {
		return fmt.Errorf("contract audit request already exists: %s", transaction.ID)
	}
	if err := state.debitBalance(transaction.Source, transaction.Asset, transaction.Amount); err != nil {
		return err
	}

	state.auditRequests[transaction.ID] = ContractAuditRequest{
		ID:            transaction.ID,
		Requester:     transaction.Source,
		Template:      action.Template,
		TemplateHash:  action.TemplateHash,
		PolicyVersion: action.PolicyVersion,
		Fee:           transaction.Amount,
		Asset:         transaction.Asset,
		Status:        ContractAuditRequestStatusPending,
		Approvals:     0,
		Rejections:    0,
		CreatedAt:     transaction.Timestamp,
	}

	return nil
}

func (engine contractAuditEngine) Attest(transaction Transaction, state *stateSnapshot) error {
	if transaction.AuditAttestation == nil {
		return errors.New("contract audit attestation is missing attestation action")
	}

	action := transaction.AuditAttestation.canonicalPayload()
	request, exists := state.auditRequests[action.RequestID]
	if !exists {
		return fmt.Errorf("contract audit request not found: %s", action.RequestID)
	}
	if request.Status != ContractAuditRequestStatusPending {
		return fmt.Errorf("contract audit request is not pending: %s", action.RequestID)
	}

	validator, exists := state.validators[transaction.Source.String()]
	if !exists {
		return fmt.Errorf("audit validator is not registered: %s", transaction.Source)
	}
	if validator.Stake < minContractAuditStake {
		return fmt.Errorf("audit validator stake is below the minimum: %s", transaction.Source)
	}
	if !validator.KYC.isValidAt(transaction.Timestamp) {
		return fmt.Errorf("audit validator kyc credential is expired: %s", transaction.Source)
	}
	if request.hasAttestationFrom(transaction.Source) {
		return fmt.Errorf("audit validator already attested: %s", transaction.Source)
	}

	reward := request.Fee / requiredContractAuditApprovals
	if reward == 0 {
		return errors.New("contract audit reward per attestation is zero")
	}

	request.Attestations = append(request.Attestations, ContractAuditAttestation{
		Validator:  transaction.Source,
		Approved:   action.Approved,
		ReportHash: action.ReportHash,
		Timestamp:  transaction.Timestamp,
	})
	slices.SortFunc(request.Attestations, func(left ContractAuditAttestation, right ContractAuditAttestation) int {
		return strings.Compare(left.Validator.String(), right.Validator.String())
	})

	state.creditBalance(transaction.Source, request.Asset, reward)

	if action.Approved {
		request.Approvals++
	} else {
		request.Rejections++
	}

	engine.updateRequestStatus(state, &request, transaction.Timestamp)
	state.auditRequests[request.ID] = request
	return nil
}

func (engine contractAuditEngine) OpenChallenge(transaction Transaction, state *stateSnapshot) error {
	if transaction.AuditChallenge == nil {
		return errors.New("contract audit challenge is missing challenge action")
	}

	action := transaction.AuditChallenge.canonicalPayload()
	if transaction.Amount < requiredContractChallengeApprovals {
		return fmt.Errorf("contract audit challenge fee must be at least %d %s", requiredContractChallengeApprovals, auditRewardAsset)
	}

	approvalKey := normalizeApprovalKey(action.Template, action.TemplateHash)
	approval, exists := state.approvedTemplates[approvalKey]
	if !exists {
		return fmt.Errorf("approved contract template not found: %s", action.Template)
	}
	if approval.Revoked {
		return fmt.Errorf("approved contract template is already revoked: %s", action.Template)
	}
	if activeChallengeID := state.pendingChallengeIDByApprovalKey(action.Template, action.TemplateHash); activeChallengeID != "" {
		return fmt.Errorf("contract audit challenge already pending: %s", activeChallengeID)
	}
	if err := state.debitBalance(transaction.Source, transaction.Asset, transaction.Amount); err != nil {
		return err
	}

	state.auditChallenges[transaction.ID] = ContractAuditChallenge{
		ID:           transaction.ID,
		Challenger:   transaction.Source,
		Template:     action.Template,
		TemplateHash: action.TemplateHash,
		EvidenceHash: action.EvidenceHash,
		Fee:          transaction.Amount,
		Asset:        transaction.Asset,
		Status:       ContractAuditChallengeStatusPending,
		CreatedAt:    transaction.Timestamp,
	}

	return nil
}

func (engine contractAuditEngine) AttestChallenge(transaction Transaction, state *stateSnapshot) error {
	if transaction.AuditChallengeAttestation == nil {
		return errors.New("contract audit challenge attestation is missing attestation action")
	}

	action := transaction.AuditChallengeAttestation.canonicalPayload()
	challenge, exists := state.auditChallenges[action.ChallengeID]
	if !exists {
		return fmt.Errorf("contract audit challenge not found: %s", action.ChallengeID)
	}
	if challenge.Status != ContractAuditChallengeStatusPending {
		return fmt.Errorf("contract audit challenge is not pending: %s", action.ChallengeID)
	}

	validator, exists := state.validators[transaction.Source.String()]
	if !exists {
		return fmt.Errorf("audit validator is not registered: %s", transaction.Source)
	}
	if validator.Stake < minContractAuditStake {
		return fmt.Errorf("audit validator stake is below the minimum: %s", transaction.Source)
	}
	if !validator.KYC.isValidAt(transaction.Timestamp) {
		return fmt.Errorf("audit validator kyc credential is expired: %s", transaction.Source)
	}
	if challenge.hasAttestationFrom(transaction.Source) {
		return fmt.Errorf("audit validator already challenged: %s", transaction.Source)
	}

	reward := challenge.Fee / requiredContractChallengeApprovals
	if reward == 0 {
		return errors.New("contract audit challenge reward per attestation is zero")
	}

	challenge.Attestations = append(challenge.Attestations, ContractChallengeAttestation{
		Validator:  transaction.Source,
		Approved:   action.Approved,
		ReportHash: action.ReportHash,
		Timestamp:  transaction.Timestamp,
	})
	slices.SortFunc(challenge.Attestations, func(left ContractChallengeAttestation, right ContractChallengeAttestation) int {
		return strings.Compare(left.Validator.String(), right.Validator.String())
	})

	state.creditBalance(transaction.Source, challenge.Asset, reward)

	if action.Approved {
		challenge.Approvals++
	} else {
		challenge.Rejections++
	}

	if err := engine.updateChallengeStatus(state, &challenge, transaction.Timestamp); err != nil {
		return err
	}
	state.auditChallenges[challenge.ID] = challenge
	return nil
}

func (request ContractAuditRequest) hasAttestationFrom(address Address) bool {
	for _, attestation := range request.Attestations {
		if attestation.Validator == address {
			return true
		}
	}

	return false
}

func (request ContractAuditRequest) approverAddresses() []Address {
	approvers := make([]Address, 0, len(request.Attestations))
	for _, attestation := range request.Attestations {
		if attestation.Approved {
			approvers = append(approvers, attestation.Validator)
		}
	}

	slices.SortFunc(approvers, func(left Address, right Address) int {
		return strings.Compare(left.String(), right.String())
	})

	return approvers
}

func (challenge ContractAuditChallenge) hasAttestationFrom(address Address) bool {
	for _, attestation := range challenge.Attestations {
		if attestation.Validator == address {
			return true
		}
	}

	return false
}

func (engine contractAuditEngine) updateRequestStatus(state *stateSnapshot, request *ContractAuditRequest, timestamp int64) {
	if request.Approvals >= requiredContractAuditApprovals {
		request.Status = ContractAuditRequestStatusApproved
		state.approvedTemplates[normalizeApprovalKey(request.Template, request.TemplateHash)] = ApprovedContractTemplate{
			Template:      request.Template,
			TemplateHash:  request.TemplateHash,
			PolicyVersion: request.PolicyVersion,
			RequestID:     request.ID,
			ApprovedAt:    timestamp,
			Approvers:     request.approverAddresses(),
		}
		return
	}

	remainingEligible := state.eligibleAuditValidatorCount(timestamp) - len(request.Attestations)
	if remainingEligible < 0 {
		remainingEligible = 0
	}
	if request.Approvals+remainingEligible < requiredContractAuditApprovals {
		request.Status = ContractAuditRequestStatusRejected
	}
}

func (engine contractAuditEngine) updateChallengeStatus(state *stateSnapshot, challenge *ContractAuditChallenge, timestamp int64) error {
	if challenge.Approvals >= requiredContractChallengeApprovals {
		approvalKey := normalizeApprovalKey(challenge.Template, challenge.TemplateHash)
		approval := state.approvedTemplates[approvalKey]
		approval.Revoked = true
		approval.RevokedAt = timestamp
		approval.RevokedBy = challenge.ID
		state.approvedTemplates[approvalKey] = approval

		challenge.Status = ContractAuditChallengeStatusSustained
		return state.slashTemplateApprovers(approval.Approvers, challenge.Challenger, challenge.Asset)
	}

	remainingEligible := state.eligibleAuditValidatorCount(timestamp) - len(challenge.Attestations)
	if remainingEligible < 0 {
		remainingEligible = 0
	}
	if challenge.Approvals+remainingEligible < requiredContractChallengeApprovals {
		challenge.Status = ContractAuditChallengeStatusRejected
	}

	return nil
}
