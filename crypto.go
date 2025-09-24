package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"os"
)

// Securely wipe sensitive data from memory
func wipeBytes(data []byte) {
	for i := range data {
		data[i] = 0
	}
}

// PBKDF2 implementation using HMAC-SHA256
func pbkdf2(password, salt []byte, iter, keyLen int) []byte {
	prf := func(key, data []byte) []byte {
		h := sha256.New()
		if len(key) > 64 { //nolint:mnd // Always 64 bytes
			h.Write(key)
			key = h.Sum(nil)
			h.Reset()
		}

		ipad := make([]byte, 64) //nolint:mnd // Always 64 bytes
		opad := make([]byte, 64) //nolint:mnd // Always 64 bytes
		_ = copy(ipad, key)
		_ = copy(opad, key)

		for i := range ipad {
			ipad[i] ^= 0x36 //nolint:mnd // Always 0x36
			opad[i] ^= 0x5c //nolint:mnd // Always 0x5c
		}

		h.Write(ipad)
		h.Write(data)
		inner := h.Sum(nil)
		h.Reset()

		h.Write(opad)
		h.Write(inner)
		return h.Sum(nil)
	}

	var result []byte
	for i := 1; len(result) < keyLen; i++ {
		u := prf(password, append(salt, byte(i>>24), byte(i>>16), byte(i>>8), byte(i))) //nolint:mnd // Const values
		f := make([]byte, len(u))
		_ = copy(f, u)

		for j := 1; j < iter; j++ {
			u = prf(password, u)
			for k := range f {
				f[k] ^= u[k]
			}
		}

		result = append(result, f...)
	}

	return result[:keyLen]
}

// Encrypt data using AES-256-GCM
func encrypt(data, password []byte) ([]byte, error) {
	// Generate random salt
	salt := make([]byte, 16) //nolint:mnd // Always 16 bytes
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %v", err)
	}

	//nolint:mnd // Derive key using PBKDF2
	key := pbkdf2(password, salt, 100000, 32)
	defer wipeBytes(key)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %v", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %v", err)
	}

	// Generate random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %v", err)
	}

	// Encrypt data
	ciphertext := gcm.Seal(nil, nonce, data, nil)

	// Combine salt + nonce + ciphertext
	result := make([]byte, 0, len(salt)+len(nonce)+len(ciphertext))
	result = append(result, salt...)
	result = append(result, nonce...)
	result = append(result, ciphertext...)

	return result, nil
}

// Decrypt data using AES-256-GCM
func decrypt(data, password []byte) ([]byte, error) {
	if len(data) < 16+12 { //nolint:mnd // salt + nonce minimum
		return nil, fmt.Errorf("invalid encrypted data")
	}

	// Extract salt, nonce, and ciphertext
	salt := data[:16]       //nolint:mnd // salt
	nonce := data[16:28]    //nolint:mnd // nonce
	ciphertext := data[28:] //nolint:mnd // ciphertext

	//nolint:mnd // Derive key using PBKDF2
	key := pbkdf2(password, salt, 100000, 32)
	defer wipeBytes(key)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %v", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %v", err)
	}

	// Decrypt data
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %v", err)
	}

	return plaintext, nil
}

// Simple cross-platform password reading
func getPassword() ([]byte, error) {
	fmt.Fprint(os.Stderr, "Password: ")

	// Simple implementation: read line from stdin
	// Note: Password will be visible on screen
	// For production use, consider using golang.org/x/term package
	reader := bufio.NewReader(os.Stdin)
	password, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read password: %v", err)
	}

	// Remove trailing newline
	if password != "" && password[len(password)-1] == '\n' {
		password = password[:len(password)-1]
	}
	if password != "" && password[len(password)-1] == '\r' {
		password = password[:len(password)-1]
	}

	return []byte(password), nil
}
