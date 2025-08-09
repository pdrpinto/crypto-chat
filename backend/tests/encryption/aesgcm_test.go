package encryption_test

import (
	"crypto/cipher"
	"crypto/pkg/encryption"
	"testing"
)

func mustAEAD(t *testing.T) cipher.AEAD {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	a, err := encryption.NewAESGCM(key)
	if err != nil {
		t.Fatalf("NewAESGCM: %v", err)
	}
	return a
}

func TestAESGCM_EncryptDecrypt_Roundtrip(t *testing.T) {
	a := mustAEAD(t)
	msg := []byte("hello world")
	ct, err := encryption.Encrypt(a, msg)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	pt, err := encryption.Decrypt(a, ct)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if string(pt) != string(msg) {
		t.Fatalf("mismatch: %q != %q", pt, msg)
	}
}

func TestAESGCM_Decrypt_Invalid(t *testing.T) {
	a := mustAEAD(t)
	if _, err := encryption.Decrypt(a, []byte("short")); err == nil {
		t.Fatalf("expected error for short ciphertext")
	}
}
