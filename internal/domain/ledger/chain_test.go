package ledger

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNewChainMinesGenesisAndValidates(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transaction := mustMint(t, "treasury", 100, "GRS", timestamp)

	chain, err := NewChain([]Transaction{transaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	if len(chain.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(chain.Blocks))
	}

	if !strings.HasPrefix(chain.Blocks[0].Hash, "0") {
		t.Fatalf("expected mined hash to satisfy difficulty, got %s", chain.Blocks[0].Hash)
	}
	if chain.Blocks[0].StateRoot == "" {
		t.Fatal("expected genesis block to commit a state root")
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("chain should validate: %v", err)
	}
}

func TestMineBlockLinksToPreviousBlock(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	genesisTransaction := mustMint(t, "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{genesisTransaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	transfer := mustTransfer(t, "treasury", "validator-1", 25, "GRS", timestamp.Add(time.Second))
	block, err := chain.MineBlock([]Transaction{transfer}, timestamp.Add(time.Second))
	if err != nil {
		t.Fatalf("MineBlock returned error: %v", err)
	}

	if block.PreviousHash != chain.Blocks[0].Hash {
		t.Fatalf("expected block to link to previous hash")
	}
	if block.StateRoot == "" {
		t.Fatal("expected mined block to include a state root")
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("chain should validate: %v", err)
	}
}

func TestValidateDetectsTampering(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transaction := mustMint(t, "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{transaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	chain.Blocks[0].Transactions[0].Amount = 101
	if err := chain.Validate(); err == nil {
		t.Fatal("expected validation to detect tampered transaction")
	}
}

func TestTransferRejectsInvalidPayload(t *testing.T) {
	_, err := NewTransfer("same", "same", 0, "GRS", time.Unix(1_700_000_000, 0).UTC())
	if err == nil {
		t.Fatal("expected invalid transaction payload to be rejected")
	}
}

func TestContractDeployAndReleaseFlow(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithApprovedEscrowTemplate(t, timestamp)
	templateHash := defaultEscrowTemplateHash()

	deploy := mustContractDeploy(
		t,
		"treasury",
		"escrow-1",
		"escrow",
		templateHash,
		300,
		"GRS",
		[]ContractArgument{
			{Key: "beneficiary", Value: "vendor-1"},
			{Key: "arbiter", Value: "arbiter-1"},
		},
		timestamp.Add(4*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{deploy}, timestamp.Add(4*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on deploy: %v", err)
	}

	treasuryBalance, err := chain.BalanceOf("treasury", "GRS")
	if err != nil {
		t.Fatalf("BalanceOf returned error: %v", err)
	}
	if treasuryBalance != 98_700 {
		t.Fatalf("expected treasury balance to be 98700 after audit fee and escrow funding, got %d", treasuryBalance)
	}

	contract, err := chain.ContractByID("escrow-1")
	if err != nil {
		t.Fatalf("ContractByID returned error: %v", err)
	}
	if contract.Balance != 300 {
		t.Fatalf("expected contract balance to be 300, got %d", contract.Balance)
	}
	if contract.StateValue("status") != "open" {
		t.Fatalf("expected escrow status to be open, got %s", contract.StateValue("status"))
	}

	release := mustContractCall(
		t,
		"arbiter-1",
		"escrow-1",
		"release",
		"GRS",
		nil,
		timestamp.Add(5*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{release}, timestamp.Add(5*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on release: %v", err)
	}

	vendorBalance, err := chain.BalanceOf("vendor-1", "GRS")
	if err != nil {
		t.Fatalf("BalanceOf returned error: %v", err)
	}
	if vendorBalance != 300 {
		t.Fatalf("expected vendor balance to be 300 after release, got %d", vendorBalance)
	}

	contract, err = chain.ContractByID("escrow-1")
	if err != nil {
		t.Fatalf("ContractByID returned error after release: %v", err)
	}
	if contract.Balance != 0 {
		t.Fatalf("expected contract balance to be 0 after release, got %d", contract.Balance)
	}
	if contract.StateValue("status") != "released" {
		t.Fatalf("expected escrow status to be released, got %s", contract.StateValue("status"))
	}

	if err := chain.Validate(); err != nil {
		t.Fatalf("chain should validate after contract execution: %v", err)
	}
}

func TestContractCallRejectsUnauthorizedCaller(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithApprovedEscrowTemplate(t, timestamp)
	templateHash := defaultEscrowTemplateHash()

	deploy := mustContractDeploy(
		t,
		"treasury",
		"escrow-1",
		"escrow",
		templateHash,
		300,
		"GRS",
		[]ContractArgument{
			{Key: "beneficiary", Value: "vendor-1"},
			{Key: "arbiter", Value: "arbiter-1"},
		},
		timestamp.Add(4*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{deploy}, timestamp.Add(4*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on deploy: %v", err)
	}

	unauthorizedCall := mustContractCall(
		t,
		"outsider",
		"escrow-1",
		"release",
		"GRS",
		nil,
		timestamp.Add(5*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{unauthorizedCall}, timestamp.Add(5*time.Second)); err == nil {
		t.Fatal("expected unauthorized contract call to fail")
	}

	if len(chain.Blocks) != 5 {
		t.Fatalf("expected unauthorized contract call to leave chain length unchanged, got %d blocks", len(chain.Blocks))
	}
}

func TestValidateDetectsTamperedStateRoot(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	transaction := mustMint(t, "treasury", 100, "GRS", timestamp)
	chain, err := NewChain([]Transaction{transaction}, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	chain.Blocks[0].StateRoot = strings.Repeat("f", 64)
	if err := chain.Validate(); err == nil {
		t.Fatal("expected validation to detect tampered state root")
	}
}

func TestContractDeployRequiresAuditApprovedTemplate(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithRegisteredAuditValidators(t, timestamp)

	deploy := mustContractDeploy(
		t,
		"treasury",
		"escrow-1",
		"escrow",
		defaultEscrowTemplateHash(),
		300,
		"GRS",
		[]ContractArgument{
			{Key: "beneficiary", Value: "vendor-1"},
			{Key: "arbiter", Value: "arbiter-1"},
		},
		timestamp.Add(2*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{deploy}, timestamp.Add(2*time.Second)); err == nil {
		t.Fatal("expected deploy without audit approval to fail")
	}
}

func TestContractAuditApprovesTemplateAfterTenValidators(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithRegisteredAuditValidators(t, timestamp)
	templateHash := defaultEscrowTemplateHash()

	request := mustContractAuditRequest(
		t,
		"treasury",
		"escrow",
		templateHash,
		"audit_policy_v1",
		1_000,
		timestamp.Add(2*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{request}, timestamp.Add(2*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit request: %v", err)
	}

	if _, err := chain.MineBlock(
		mustContractAuditAttestations(t, request.ID, true, timestamp.Add(3*time.Second)),
		timestamp.Add(3*time.Second),
	); err != nil {
		t.Fatalf("MineBlock returned error on audit attestations: %v", err)
	}

	requestState, err := chain.AuditRequestByID(request.ID)
	if err != nil {
		t.Fatalf("AuditRequestByID returned error: %v", err)
	}
	if requestState.Status != ContractAuditRequestStatusApproved {
		t.Fatalf("expected approved audit request, got %s", requestState.Status)
	}
	if requestState.Approvals != requiredContractAuditApprovals {
		t.Fatalf("expected %d approvals, got %d", requiredContractAuditApprovals, requestState.Approvals)
	}

	approval, err := chain.ApprovedTemplate("escrow", templateHash)
	if err != nil {
		t.Fatalf("ApprovedTemplate returned error: %v", err)
	}
	if approval.RequestID != request.ID {
		t.Fatalf("expected approval to reference request %s, got %s", request.ID, approval.RequestID)
	}
	if len(approval.Approvers) != requiredContractAuditApprovals {
		t.Fatalf("expected %d approvers, got %d", requiredContractAuditApprovals, len(approval.Approvers))
	}

	validatorBalance, err := chain.BalanceOf("validator-1", "GRS")
	if err != nil {
		t.Fatalf("BalanceOf returned error: %v", err)
	}
	if validatorBalance != 5_100 {
		t.Fatalf("expected validator-1 balance to include audit reward, got %d", validatorBalance)
	}
}

func TestContractAuditRejectsTemplateOnNegativeAttestation(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithRegisteredAuditValidators(t, timestamp)
	templateHash := defaultEscrowTemplateHash()

	request := mustContractAuditRequest(
		t,
		"treasury",
		"escrow",
		templateHash,
		"audit_policy_v1",
		1_000,
		timestamp.Add(2*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{request}, timestamp.Add(2*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit request: %v", err)
	}

	rejection := mustContractAuditAttestation(
		t,
		"validator-1",
		request.ID,
		false,
		HashBytes([]byte("audit-report-rejected")).String(),
		timestamp.Add(3*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{rejection}, timestamp.Add(3*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit rejection: %v", err)
	}

	requestState, err := chain.AuditRequestByID(request.ID)
	if err != nil {
		t.Fatalf("AuditRequestByID returned error: %v", err)
	}
	if requestState.Status != ContractAuditRequestStatusRejected {
		t.Fatalf("expected rejected audit request, got %s", requestState.Status)
	}
	if requestState.Rejections != 1 {
		t.Fatalf("expected exactly one rejection, got %d", requestState.Rejections)
	}

	if _, err := chain.ApprovedTemplate("escrow", templateHash); err == nil {
		t.Fatal("expected rejected template to remain unapproved")
	}
}

func TestContractAuditStaysPendingWhenQuorumStillReachable(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithRegisteredAuditValidatorsCount(t, timestamp, 11)
	templateHash := defaultEscrowTemplateHash()

	request := mustContractAuditRequest(
		t,
		"treasury",
		"escrow",
		templateHash,
		"audit_policy_v1",
		1_100,
		timestamp.Add(2*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{request}, timestamp.Add(2*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit request: %v", err)
	}

	rejection := mustContractAuditAttestation(
		t,
		"validator-1",
		request.ID,
		false,
		HashBytes([]byte("audit-report-soft-reject")).String(),
		timestamp.Add(3*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{rejection}, timestamp.Add(3*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit rejection: %v", err)
	}

	requestState, err := chain.AuditRequestByID(request.ID)
	if err != nil {
		t.Fatalf("AuditRequestByID returned error: %v", err)
	}
	if requestState.Status != ContractAuditRequestStatusPending {
		t.Fatalf("expected audit request to stay pending while quorum remains reachable, got %s", requestState.Status)
	}
	if requestState.Rejections != 1 {
		t.Fatalf("expected exactly one rejection, got %d", requestState.Rejections)
	}
}

func TestAuditValidatorRegistrationRejectsExpiredKYC(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	genesis := []Transaction{
		mustMint(t, "validator-1", 15_000, "GRS", timestamp),
	}

	chain, err := NewChain(genesis, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	registration := mustAuditValidatorRegister(
		t,
		"validator-1",
		minContractAuditStake,
		"https://validator-1.gressus.example",
		testKYCProof("validator-1", timestamp.Add(-time.Second)),
		timestamp.Add(time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{registration}, timestamp.Add(time.Second)); err == nil {
		t.Fatal("expected expired kyc to block validator registration")
	}
}

func TestAuditAttestationRejectsExpiredKYC(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	genesis := []Transaction{
		mustMint(t, "treasury", 10_000, "GRS", timestamp),
		mustMint(t, "validator-1", 15_000, "GRS", timestamp),
	}

	chain, err := NewChain(genesis, 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	registration := mustAuditValidatorRegister(
		t,
		"validator-1",
		minContractAuditStake,
		"https://validator-1.gressus.example",
		testKYCProof("validator-1", timestamp.Add(2*time.Second)),
		timestamp.Add(time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{registration}, timestamp.Add(time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on validator registration: %v", err)
	}

	request := mustContractAuditRequest(
		t,
		"treasury",
		"escrow",
		defaultEscrowTemplateHash(),
		"audit_policy_v1",
		1_000,
		timestamp.Add(2*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{request}, timestamp.Add(2*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit request: %v", err)
	}

	attestation := mustContractAuditAttestation(
		t,
		"validator-1",
		request.ID,
		true,
		HashBytes([]byte("expired-kyc-attestation")).String(),
		timestamp.Add(3*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{attestation}, timestamp.Add(3*time.Second)); err == nil {
		t.Fatal("expected expired kyc to block attestation")
	}
}

func TestContractChallengeRevokesTemplateAndSlashesApprovers(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithApprovedEscrowTemplate(t, timestamp)

	challenge := mustContractAuditChallenge(
		t,
		"researcher-1",
		"escrow",
		defaultEscrowTemplateHash(),
		HashBytes([]byte("exploit:escrow-reentrancy")).String(),
		1_000,
		timestamp.Add(4*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{challenge}, timestamp.Add(4*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on challenge request: %v", err)
	}

	if _, err := chain.MineBlock(
		mustContractAuditChallengeAttestations(t, challenge.ID, true, timestamp.Add(5*time.Second)),
		timestamp.Add(5*time.Second),
	); err != nil {
		t.Fatalf("MineBlock returned error on challenge attestations: %v", err)
	}

	challengeState, err := chain.AuditChallengeByID(challenge.ID)
	if err != nil {
		t.Fatalf("AuditChallengeByID returned error: %v", err)
	}
	if challengeState.Status != ContractAuditChallengeStatusSustained {
		t.Fatalf("expected sustained challenge, got %s", challengeState.Status)
	}
	if challengeState.Approvals != requiredContractChallengeApprovals {
		t.Fatalf("expected %d challenge approvals, got %d", requiredContractChallengeApprovals, challengeState.Approvals)
	}

	approval, err := chain.ApprovedTemplate("escrow", defaultEscrowTemplateHash())
	if err != nil {
		t.Fatalf("ApprovedTemplate returned error: %v", err)
	}
	if !approval.Revoked {
		t.Fatal("expected approved template to be revoked after sustained challenge")
	}
	if approval.RevokedBy != challenge.ID {
		t.Fatalf("expected revocation to reference challenge %s, got %s", challenge.ID, approval.RevokedBy)
	}

	validator, err := chain.AuditValidatorByAddress("validator-1")
	if err != nil {
		t.Fatalf("AuditValidatorByAddress returned error: %v", err)
	}
	if validator.Stake != minContractAuditStake-contractAuditSlashAmount {
		t.Fatalf("expected validator-1 stake to be slashed to %d, got %d", minContractAuditStake-contractAuditSlashAmount, validator.Stake)
	}

	researcherBalance, err := chain.BalanceOf("researcher-1", "GRS")
	if err != nil {
		t.Fatalf("BalanceOf returned error: %v", err)
	}
	if researcherBalance != 14_000 {
		t.Fatalf("expected researcher-1 balance to be 14000 after slash reward, got %d", researcherBalance)
	}
}

func TestContractDeployRejectsRevokedTemplate(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithSustainedEscrowChallenge(t, timestamp)

	deploy := mustContractDeploy(
		t,
		"treasury",
		"escrow-2",
		"escrow",
		defaultEscrowTemplateHash(),
		300,
		"GRS",
		[]ContractArgument{
			{Key: "beneficiary", Value: "vendor-2"},
			{Key: "arbiter", Value: "arbiter-1"},
		},
		timestamp.Add(6*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{deploy}, timestamp.Add(6*time.Second)); err == nil {
		t.Fatal("expected deploy on revoked template to fail")
	}
}

func TestContractChallengeRejectsOnNegativeChallengeAttestation(t *testing.T) {
	timestamp := time.Unix(1_700_000_000, 0).UTC()
	chain := mustChainWithApprovedEscrowTemplate(t, timestamp)

	challenge := mustContractAuditChallenge(
		t,
		"researcher-1",
		"escrow",
		defaultEscrowTemplateHash(),
		HashBytes([]byte("challenge:evidence")).String(),
		1_000,
		timestamp.Add(4*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{challenge}, timestamp.Add(4*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on challenge request: %v", err)
	}

	rejection := mustContractAuditChallengeAttestation(
		t,
		"validator-1",
		challenge.ID,
		false,
		HashBytes([]byte("challenge:rejected")).String(),
		timestamp.Add(5*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{rejection}, timestamp.Add(5*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on challenge rejection: %v", err)
	}

	challengeState, err := chain.AuditChallengeByID(challenge.ID)
	if err != nil {
		t.Fatalf("AuditChallengeByID returned error: %v", err)
	}
	if challengeState.Status != ContractAuditChallengeStatusRejected {
		t.Fatalf("expected rejected challenge, got %s", challengeState.Status)
	}

	approval, err := chain.ApprovedTemplate("escrow", defaultEscrowTemplateHash())
	if err != nil {
		t.Fatalf("ApprovedTemplate returned error: %v", err)
	}
	if approval.Revoked {
		t.Fatal("expected negative challenge attestation to keep template active")
	}
}

func mustTransfer(
	t *testing.T,
	source string,
	destination string,
	amount uint64,
	asset string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewTransfer(source, destination, amount, asset, timestamp)
	if err != nil {
		t.Fatalf("NewTransfer returned error: %v", err)
	}

	return transaction
}

func mustContractDeploy(
	t *testing.T,
	source string,
	contractID string,
	template string,
	templateHash string,
	amount uint64,
	asset string,
	params []ContractArgument,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewContractDeploy(source, contractID, template, templateHash, amount, asset, params, timestamp)
	if err != nil {
		t.Fatalf("NewContractDeploy returned error: %v", err)
	}

	return transaction
}

func mustAuditValidatorRegister(
	t *testing.T,
	source string,
	stake uint64,
	domain string,
	kyc KYCProof,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewAuditValidatorRegister(source, stake, domain, kyc, timestamp)
	if err != nil {
		t.Fatalf("NewAuditValidatorRegister returned error: %v", err)
	}

	return transaction
}

func mustContractAuditRequest(
	t *testing.T,
	source string,
	template string,
	templateHash string,
	policyVersion string,
	fee uint64,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewContractAuditRequest(source, template, templateHash, policyVersion, fee, timestamp)
	if err != nil {
		t.Fatalf("NewContractAuditRequest returned error: %v", err)
	}

	return transaction
}

func mustContractAuditAttestation(
	t *testing.T,
	source string,
	requestID string,
	approved bool,
	reportHash string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewContractAuditAttestation(source, requestID, approved, reportHash, timestamp)
	if err != nil {
		t.Fatalf("NewContractAuditAttestation returned error: %v", err)
	}

	return transaction
}

func mustContractAuditChallenge(
	t *testing.T,
	source string,
	template string,
	templateHash string,
	evidenceHash string,
	fee uint64,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewContractAuditChallenge(source, template, templateHash, evidenceHash, fee, timestamp)
	if err != nil {
		t.Fatalf("NewContractAuditChallenge returned error: %v", err)
	}

	return transaction
}

func mustContractAuditChallengeAttestation(
	t *testing.T,
	source string,
	challengeID string,
	approved bool,
	reportHash string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewContractAuditChallengeAttestation(source, challengeID, approved, reportHash, timestamp)
	if err != nil {
		t.Fatalf("NewContractAuditChallengeAttestation returned error: %v", err)
	}

	return transaction
}

func mustContractCall(
	t *testing.T,
	source string,
	contractID string,
	method string,
	asset string,
	params []ContractArgument,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewContractCall(source, contractID, method, asset, params, timestamp)
	if err != nil {
		t.Fatalf("NewContractCall returned error: %v", err)
	}

	return transaction
}

func mustMint(
	t *testing.T,
	destination string,
	amount uint64,
	asset string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewMint(destination, amount, asset, timestamp)
	if err != nil {
		t.Fatalf("NewMint returned error: %v", err)
	}

	return transaction
}

func mustBurn(
	t *testing.T,
	source string,
	amount uint64,
	asset string,
	timestamp time.Time,
) Transaction {
	t.Helper()

	transaction, err := NewBurn(source, amount, asset, timestamp)
	if err != nil {
		t.Fatalf("NewBurn returned error: %v", err)
	}

	return transaction
}

func defaultEscrowTemplateHash() string {
	return HashBytes([]byte("built-in:escrow:v1")).String()
}

func mustChainWithRegisteredAuditValidators(t *testing.T, timestamp time.Time) *Chain {
	t.Helper()

	chain, err := NewChain(mustGenesisTransactionsForAudits(t, timestamp, requiredContractAuditApprovals), 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	if _, err := chain.MineBlock(mustAuditValidatorRegistrations(t, timestamp.Add(time.Second), requiredContractAuditApprovals), timestamp.Add(time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on validator registration: %v", err)
	}

	return chain
}

func mustChainWithRegisteredAuditValidatorsCount(t *testing.T, timestamp time.Time, validatorCount int) *Chain {
	t.Helper()

	chain, err := NewChain(mustGenesisTransactionsForAudits(t, timestamp, validatorCount), 1, timestamp)
	if err != nil {
		t.Fatalf("NewChain returned error: %v", err)
	}

	if _, err := chain.MineBlock(mustAuditValidatorRegistrations(t, timestamp.Add(time.Second), validatorCount), timestamp.Add(time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on validator registration: %v", err)
	}

	return chain
}

func mustChainWithApprovedEscrowTemplate(t *testing.T, timestamp time.Time) *Chain {
	t.Helper()

	chain := mustChainWithRegisteredAuditValidators(t, timestamp)
	request := mustContractAuditRequest(
		t,
		"treasury",
		"escrow",
		defaultEscrowTemplateHash(),
		"audit_policy_v1",
		1_000,
		timestamp.Add(2*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{request}, timestamp.Add(2*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on audit request: %v", err)
	}

	if _, err := chain.MineBlock(
		mustContractAuditAttestations(t, request.ID, true, timestamp.Add(3*time.Second)),
		timestamp.Add(3*time.Second),
	); err != nil {
		t.Fatalf("MineBlock returned error on audit attestation: %v", err)
	}

	return chain
}

func mustGenesisTransactionsForAudits(t *testing.T, timestamp time.Time, validatorCount int) []Transaction {
	t.Helper()

	transactions := []Transaction{
		mustMint(t, "treasury", 100_000, "GRS", timestamp),
		mustMint(t, "researcher-1", 5_000, "GRS", timestamp),
	}

	for validatorIndex := 1; validatorIndex <= validatorCount; validatorIndex++ {
		transactions = append(
			transactions,
			mustMint(t, validatorAddress(validatorIndex), 15_000, "GRS", timestamp),
		)
	}

	return transactions
}

func mustAuditValidatorRegistrations(t *testing.T, timestamp time.Time, validatorCount int) []Transaction {
	t.Helper()

	transactions := make([]Transaction, 0, validatorCount)
	for validatorIndex := 1; validatorIndex <= validatorCount; validatorIndex++ {
		transactions = append(
			transactions,
			mustAuditValidatorRegister(
				t,
				validatorAddress(validatorIndex),
				minContractAuditStake,
				"https://"+validatorAddress(validatorIndex)+".gressus.example",
				testKYCProof(validatorAddress(validatorIndex), timestamp.Add(365*24*time.Hour)),
				timestamp,
			),
		)
	}

	return transactions
}

func mustContractAuditAttestations(
	t *testing.T,
	requestID string,
	approved bool,
	timestamp time.Time,
) []Transaction {
	t.Helper()

	transactions := make([]Transaction, 0, requiredContractAuditApprovals)
	for validatorIndex := 1; validatorIndex <= requiredContractAuditApprovals; validatorIndex++ {
		transactions = append(
			transactions,
			mustContractAuditAttestation(
				t,
				validatorAddress(validatorIndex),
				requestID,
				approved,
				HashBytes([]byte("report:"+requestID+":"+validatorAddress(validatorIndex))).String(),
				timestamp,
			),
		)
	}

	return transactions
}

func mustContractAuditChallengeAttestations(
	t *testing.T,
	challengeID string,
	approved bool,
	timestamp time.Time,
) []Transaction {
	t.Helper()

	transactions := make([]Transaction, 0, requiredContractChallengeApprovals)
	for validatorIndex := 1; validatorIndex <= requiredContractChallengeApprovals; validatorIndex++ {
		transactions = append(
			transactions,
			mustContractAuditChallengeAttestation(
				t,
				validatorAddress(validatorIndex),
				challengeID,
				approved,
				HashBytes([]byte("challenge-report:"+challengeID+":"+validatorAddress(validatorIndex))).String(),
				timestamp,
			),
		)
	}

	return transactions
}

func mustChainWithSustainedEscrowChallenge(t *testing.T, timestamp time.Time) *Chain {
	t.Helper()

	chain := mustChainWithApprovedEscrowTemplate(t, timestamp)
	challenge := mustContractAuditChallenge(
		t,
		"researcher-1",
		"escrow",
		defaultEscrowTemplateHash(),
		HashBytes([]byte("sustained-exploit:escrow")).String(),
		1_000,
		timestamp.Add(4*time.Second),
	)
	if _, err := chain.MineBlock([]Transaction{challenge}, timestamp.Add(4*time.Second)); err != nil {
		t.Fatalf("MineBlock returned error on challenge request: %v", err)
	}

	if _, err := chain.MineBlock(
		mustContractAuditChallengeAttestations(t, challenge.ID, true, timestamp.Add(5*time.Second)),
		timestamp.Add(5*time.Second),
	); err != nil {
		t.Fatalf("MineBlock returned error on challenge attestation: %v", err)
	}

	return chain
}

func validatorAddress(index int) string {
	return fmt.Sprintf("validator-%d", index)
}

func testKYCProof(subject string, expiresAt time.Time) KYCProof {
	return KYCProof{
		Provider:       "gressus_kyc_v1",
		SubjectHash:    HashBytes([]byte("subject:" + subject)).String(),
		CredentialHash: HashBytes([]byte("credential:" + subject)).String(),
		ExpiresAt:      expiresAt.Unix(),
	}
}
