package blockchain

import "errors"

func MerkleRoot(transactions []Transaction) (string, error) {
	if len(transactions) == 0 {
		return HashBytes(nil).String(), nil
	}

	level := make([]Hash, 0, len(transactions))
	for _, transaction := range transactions {
		if err := transaction.Validate(); err != nil {
			return "", err
		}

		hash, err := transaction.Hash()
		if err != nil {
			return "", err
		}
		level = append(level, hash)
	}

	root, err := merkleRootFromLevel(level)
	if err != nil {
		return "", err
	}

	return root.String(), nil
}

func merkleRootFromLevel(level []Hash) (Hash, error) {
	if len(level) == 0 {
		return Hash{}, errors.New("merkle level is empty")
	}

	for len(level) > 1 {
		nextLevel := make([]Hash, 0, (len(level)+1)/2)
		for index := 0; index < len(level); index += 2 {
			left := level[index]
			right := left
			if index+1 < len(level) {
				right = level[index+1]
			}

			combined := make([]byte, 0, len(left)+len(right))
			combined = append(combined, left[:]...)
			combined = append(combined, right[:]...)
			nextLevel = append(nextLevel, HashBytes(combined))
		}
		level = nextLevel
	}

	return level[0], nil
}
