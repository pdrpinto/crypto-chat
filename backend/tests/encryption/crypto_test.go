package encryption_test

import (
	"bytes"
	"crypto/pkg/encryption"
	"testing"
)

func TestX25519_DeriveSharedSecret_Symmetric(t *testing.T) {
	privA, pubA, err := encryption.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair A: %v", err)
	}
	privB, pubB, err := encryption.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair B: %v", err)
	}

	secretAB, err := encryption.DeriveSharedSecret(privA, pubB)
	if err != nil {
		t.Fatalf("DeriveSharedSecret AB: %v", err)
	}
	secretBA, err := encryption.DeriveSharedSecret(privB, pubA)
	if err != nil {
		t.Fatalf("DeriveSharedSecret BA: %v", err)
	}

	if !bytes.Equal(secretAB[:], secretBA[:]) {
		t.Fatalf("shared secrets differ")
	}
	var zero [32]byte
	if bytes.Equal(secretAB[:], zero[:]) {
		t.Fatalf("shared secret is zero")
	}
}
