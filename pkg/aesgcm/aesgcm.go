package aesgcm

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

var errCiphertextTooShort = errors.New("AES-GCM ciphertext is too short")

// Cipher encrypts and authenticates data with AES-GCM.
type Cipher struct {
	aead cipher.AEAD
}

func New(key []byte) (*Cipher, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &Cipher{aead: aead}, nil
}

// Encrypt returns nonce || ciphertext || authentication tag.
func (c *Cipher) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	sealed := make([]byte, len(nonce), len(nonce)+len(plaintext)+c.aead.Overhead())
	copy(sealed, nonce)
	return c.aead.Seal(sealed, nonce, plaintext, nil), nil
}

func (c *Cipher) Decrypt(encrypted []byte) ([]byte, error) {
	nonceSize := c.aead.NonceSize()
	if len(encrypted) < nonceSize+c.aead.Overhead() {
		return nil, errCiphertextTooShort
	}

	nonce := encrypted[:nonceSize]
	ciphertext := encrypted[nonceSize:]
	return c.aead.Open(nil, nonce, ciphertext, nil)
}
