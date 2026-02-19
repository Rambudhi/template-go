package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

// Encrypt encrypt a plaintext using AES-xxx algorithm
//
// The result may be then encoded into base64 or hex
func Encrypt(plaintext []byte, key []byte) ([]byte, error) {
	return encrypt(plaintext, key)
}

// EncryptAsHex encrypt a plaintext using AES-xxx algorithm.
//
// The result is hex encoded
func EncryptAsHex(plaintext []byte, key []byte) (string, error) {
	ciphertext, err := encrypt(plaintext, key)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a ciphertext that uses AES-xxx as the algorithm
func Decrypt(ciphertextBytes []byte, key []byte) ([]byte, error) {
	return decrypt(ciphertextBytes, key)
}

// DecryptFromHex decrypts a ciphertext that uses AES-xxx from hex encoded format
func DecryptFromHex(ciphertextHex string, key []byte) ([]byte, error) {
	ciphertextHex = strings.TrimSpace(ciphertextHex)

	ciphertextBytes, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return nil, err
	}

	return decrypt(ciphertextBytes, key)
}

func encrypt(plaintext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	padding := aes.BlockSize - len(plaintext)%aes.BlockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	plaintext = append(plaintext, padtext...)

	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	if len(plaintext) == 0 || len(plaintext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid block size for encryption")
	}
	if len(ciphertext[aes.BlockSize:]) < len(plaintext) {
		return nil, fmt.Errorf("block size is les than plaintext")
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], plaintext)

	return ciphertext, nil
}

func decrypt(ciphertextBytes []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	if len(ciphertextBytes) < aes.BlockSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	iv := ciphertextBytes[:aes.BlockSize]
	ciphertextBytes = ciphertextBytes[aes.BlockSize:]

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertextBytes, ciphertextBytes)

	padding := int(ciphertextBytes[len(ciphertextBytes)-1])
	if padding > aes.BlockSize || padding == 0 {
		return nil, fmt.Errorf("invalid padding size")
	}
	for i := 0; i < padding; i++ {
		if ciphertextBytes[len(ciphertextBytes)-1-i] != byte(padding) {
			return nil, fmt.Errorf("invalid padding")
		}
	}
	ciphertextBytes = ciphertextBytes[:len(ciphertextBytes)-padding]

	return ciphertextBytes, nil
}
