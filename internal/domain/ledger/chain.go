package ledger

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Chain struct {
	Blocks     []Block `json:"blocks"`
	Difficulty int     `json:"difficulty"`
	state      *stateSnapshot
}

func NewChain(genesisTransactions []Transaction, difficulty int, timestamp time.Time) (*Chain, error) {
	if difficulty < 0 {
		return nil, errors.New("difficulty must not be negative")
	}

	engine := newStateTransitionEngine()
	state, err := engine.Apply(nil, genesisTransactions)
	if err != nil {
		return nil, err
	}

	stateRoot, err := state.Root()
	if err != nil {
		return nil, err
	}

	genesisBlock, err := NewBlock(0, "", genesisTransactions, stateRoot, timestamp)
	if err != nil {
		return nil, err
	}

	if err := genesisBlock.Mine(difficulty); err != nil {
		return nil, err
	}

	chain := &Chain{
		Blocks:     []Block{genesisBlock},
		Difficulty: difficulty,
		state:      state,
	}

	return chain, nil
}

func (chain *Chain) MineBlock(transactions []Transaction, timestamp time.Time) (*Block, error) {
	if chain == nil {
		return nil, errors.New("chain is nil")
	}

	if len(chain.Blocks) == 0 {
		return nil, errors.New("chain has no genesis block")
	}

	currentState, err := chain.ensureState()
	if err != nil {
		return nil, err
	}

	engine := newStateTransitionEngine()
	nextState, err := engine.Apply(currentState, transactions)
	if err != nil {
		return nil, err
	}

	stateRoot, err := nextState.Root()
	if err != nil {
		return nil, err
	}

	previousBlock := chain.Blocks[len(chain.Blocks)-1]
	block, err := NewBlock(previousBlock.Index+1, previousBlock.Hash, transactions, stateRoot, timestamp)
	if err != nil {
		return nil, err
	}

	if err := block.Mine(chain.Difficulty); err != nil {
		return nil, err
	}

	if err := block.Validate(&previousBlock, chain.Difficulty); err != nil {
		return nil, err
	}

	chain.Blocks = append(chain.Blocks, block)
	chain.state = nextState
	return &chain.Blocks[len(chain.Blocks)-1], nil
}

func (chain *Chain) Validate() error {
	if chain == nil {
		return errors.New("chain is nil")
	}
	if chain.Difficulty < 0 {
		return errors.New("difficulty must not be negative")
	}

	if len(chain.Blocks) == 0 {
		return errors.New("chain has no blocks")
	}

	engine := newStateTransitionEngine()
	var currentState *stateSnapshot

	for index := range chain.Blocks {
		var previousBlock *Block
		if index > 0 {
			previousBlock = &chain.Blocks[index-1]
		}

		if err := chain.Blocks[index].Validate(previousBlock, chain.Difficulty); err != nil {
			return err
		}

		nextState, err := engine.Apply(currentState, chain.Blocks[index].Transactions)
		if err != nil {
			return err
		}

		if strings.TrimSpace(chain.Blocks[index].StateRoot) != "" {
			stateRoot, err := nextState.Root()
			if err != nil {
				return err
			}
			if chain.Blocks[index].StateRoot != stateRoot {
				return errors.New("block state root does not match executed transactions")
			}
		}

		currentState = nextState
	}

	chain.state = currentState
	return nil
}

func (chain *Chain) BalanceOf(address string, asset string) (uint64, error) {
	assetSymbol, err := NewAssetSymbol(asset)
	if err != nil {
		return 0, err
	}

	state, err := chain.ensureState()
	if err != nil {
		return 0, err
	}

	return state.BalanceOf(NormalizeAddress(address), assetSymbol), nil
}

func (chain *Chain) ContractByID(contractID string) (Contract, error) {
	normalizedID := normalizeContractIdentifier(contractID)
	if err := validateContractIdentifier(normalizedID, "contract id"); err != nil {
		return Contract{}, err
	}

	state, err := chain.ensureState()
	if err != nil {
		return Contract{}, err
	}

	contract, exists := state.ContractByID(normalizedID)
	if !exists {
		return Contract{}, fmt.Errorf("contract not found: %s", normalizedID)
	}

	return contract, nil
}

func (chain *Chain) AuditValidatorByAddress(address string) (ContractAuditValidator, error) {
	state, err := chain.ensureState()
	if err != nil {
		return ContractAuditValidator{}, err
	}

	validator, exists := state.AuditValidatorByAddress(NormalizeAddress(address))
	if !exists {
		return ContractAuditValidator{}, fmt.Errorf("audit validator not found: %s", strings.TrimSpace(address))
	}

	return validator, nil
}

func (chain *Chain) AuditRequestByID(requestID string) (ContractAuditRequest, error) {
	if err := validateDigestString(requestID, "contract audit request id"); err != nil {
		return ContractAuditRequest{}, err
	}

	state, err := chain.ensureState()
	if err != nil {
		return ContractAuditRequest{}, err
	}

	request, exists := state.AuditRequestByID(requestID)
	if !exists {
		return ContractAuditRequest{}, fmt.Errorf("contract audit request not found: %s", requestID)
	}

	return request, nil
}

func (chain *Chain) ApprovedTemplate(template string, templateHash string) (ApprovedContractTemplate, error) {
	normalizedTemplate := normalizeContractIdentifier(template)
	if err := validateContractIdentifier(normalizedTemplate, "contract template"); err != nil {
		return ApprovedContractTemplate{}, err
	}
	if err := validateDigestString(templateHash, "contract template hash"); err != nil {
		return ApprovedContractTemplate{}, err
	}

	state, err := chain.ensureState()
	if err != nil {
		return ApprovedContractTemplate{}, err
	}

	approval, exists := state.ApprovedTemplate(normalizedTemplate, templateHash)
	if !exists {
		return ApprovedContractTemplate{}, fmt.Errorf("approved contract template not found: %s", normalizedTemplate)
	}

	return approval, nil
}

func (chain *Chain) AuditChallengeByID(challengeID string) (ContractAuditChallenge, error) {
	if err := validateDigestString(challengeID, "contract audit challenge id"); err != nil {
		return ContractAuditChallenge{}, err
	}

	state, err := chain.ensureState()
	if err != nil {
		return ContractAuditChallenge{}, err
	}

	challenge, exists := state.AuditChallengeByID(challengeID)
	if !exists {
		return ContractAuditChallenge{}, fmt.Errorf("contract audit challenge not found: %s", challengeID)
	}

	return challenge, nil
}

func (chain *Chain) ensureState() (*stateSnapshot, error) {
	if chain == nil {
		return nil, errors.New("chain is nil")
	}

	if chain.state != nil {
		return chain.state, nil
	}

	if err := chain.Validate(); err != nil {
		return nil, err
	}

	return chain.state, nil
}
