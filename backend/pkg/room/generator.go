package room

import (
	"fmt"
	"github.com/tyler-smith/go-bip39"
)

// Retorna um mnemonic bip39 de 12 palavras, com entropia 128 bits
func GenerateSeedPhrase() (string, error) {
	entropy, err := bip39.NewEntropy(128) // 128 bits de entropia
	if err != nil {
		return "", fmt.Errorf("bip39.NewEntropy() failed: %w", err)
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return "", fmt.Errorf("bip39.NewMnemonic() failed: %w", err)
	}
	return mnemonic, nil
}
