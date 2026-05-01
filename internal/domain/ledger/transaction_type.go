package ledger

type TransactionType string

const (
	TransactionTypeTransfer                          TransactionType = "transfer"
	TransactionTypeMint                              TransactionType = "mint"
	TransactionTypeBurn                              TransactionType = "burn"
	TransactionTypeContractDeploy                    TransactionType = "contract_deploy"
	TransactionTypeContractCall                      TransactionType = "contract_call"
	TransactionTypeAuditValidatorRegister            TransactionType = "audit_validator_register"
	TransactionTypeContractAuditRequest              TransactionType = "contract_audit_request"
	TransactionTypeContractAuditAttestation          TransactionType = "contract_audit_attestation"
	TransactionTypeContractAuditChallenge            TransactionType = "contract_audit_challenge"
	TransactionTypeContractAuditChallengeAttestation TransactionType = "contract_audit_challenge_attestation"
)

func (transactionType TransactionType) IsValid() bool {
	switch transactionType {
	case TransactionTypeTransfer,
		TransactionTypeMint,
		TransactionTypeBurn,
		TransactionTypeContractDeploy,
		TransactionTypeContractCall,
		TransactionTypeAuditValidatorRegister,
		TransactionTypeContractAuditRequest,
		TransactionTypeContractAuditAttestation,
		TransactionTypeContractAuditChallenge,
		TransactionTypeContractAuditChallengeAttestation:
		return true
	default:
		return false
	}
}

func (transactionType TransactionType) IsContract() bool {
	switch transactionType {
	case TransactionTypeContractDeploy, TransactionTypeContractCall:
		return true
	default:
		return false
	}
}
