package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

var ErrInvalidCiphertext = errors.New("dados cifrados invalidos")

// NewAESGCM recebe uma chave de 32 bytes e retorna um AEAD AES-GCM
func NewAESGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Encrypt prefixa nonce aleatorio ao ciphertext
func Encrypt(aead cipher.AEAD, plaintext []byte) ([]byte, error) {
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ct := aead.Seal(nil, nonce, plaintext, nil)
	return append(nonce, ct...), nil
}

// Decrypt separa nonce + ciphertext e abre
func Decrypt(aead cipher.AEAD, data []byte) ([]byte, error) {
	ns := aead.NonceSize()
	if len(data) < ns {
		return nil, ErrInvalidCiphertext
	}
	nonce, ct := data[:ns], data[ns:]
	return aead.Open(nil, nonce, ct, nil)
}
