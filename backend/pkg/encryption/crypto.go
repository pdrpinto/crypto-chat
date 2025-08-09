package encryption

import (
	"crypto/rand"
	"fmt"

	"golang.org/x/crypto/curve25519"
)

// GenerateKeyPair gera um par (privado, publico) para X25519
func GenerateKeyPair() (priv, pub [32]byte, err error) {
	if _, err = rand.Read(priv[:]); err != nil {
		return
	}
	// conformes x25519
	priv[0] &= 248
	priv[31] &= 127
	priv[31] |= 64

	curve25519.ScalarBaseMult(&pub, &priv)
	return
}

// DeriveSharedSecret faz DH(priv, peerPub)

func DeriveSharedSecret(priv, peerPub [32]byte) ([32]byte, error) {
	// X25519 aceita slices e devolve []byte de 32 bytes + erro
	shared, err := curve25519.X25519(priv[:], peerPub[:])
	if err != nil {
		return [32]byte{}, fmt.Errorf("curve25519.X25519 failed: %w", err)
	}
	var secret [32]byte
	copy(secret[:], shared)

	return secret, nil
}
