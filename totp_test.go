package main

import (
	"testing"
	"time"
)

const testS3cret = "JBSWY3DPEHPK3PXP"

func TestGenerateTOTP(t *testing.T) {
	// Test with known secret and timestamp
	secret := testS3cret
	timestamp := int64(1234567890) // Fixed timestamp for reproducible test

	code, err := generateTOTP(secret, timestamp)
	if err != nil {
		t.Fatalf("generateTOTP failed: %v", err)
	}

	// Code should be 6 digits
	if len(code) != 6 {
		t.Errorf("Expected 6 digits, got %d: %s", len(code), code)
	}

	// Code should be numeric
	for _, c := range code {
		if c < '0' || c > '9' {
			t.Errorf("Non-numeric character in code: %s", code)
		}
	}
}

func TestValidateSecret(t *testing.T) {
	tests := []struct {
		secret string
		valid  bool
	}{
		{testS3cret, true},         // Valid base32
		{"ABCDEFGHIJKLMNOP", true}, // Valid base32
		{"invalid!", false},        // Invalid characters
		{"ABC", false},             // Too short
		{"", false},                // Empty
	}

	for _, test := range tests {
		err := validateSecret(test.secret)
		if test.valid && err != nil {
			t.Errorf("Expected %s to be valid, got error: %v", test.secret, err)
		}
		if !test.valid && err == nil {
			t.Errorf("Expected %s to be invalid, got no error", test.secret)
		}
	}
}

func TestGenerateCurrentTOTP(t *testing.T) {
	secret := testS3cret

	code, err := generateCurrentTOTP(secret)
	if err != nil {
		t.Fatalf("generateCurrentTOTP failed: %v", err)
	}

	if len(code) != 6 {
		t.Errorf("Expected 6 digits, got %d: %s", len(code), code)
	}
}

func TestConfigSerialization(t *testing.T) {
	// Test config serialization/deserialization
	config := NewConfig()
	config.Secrets["test1"] = []byte(testS3cret)
	config.Secrets["test2"] = []byte("ABCDEFGHIJKLMNOP")

	// Serialize
	data, err := serializeConfig(config)
	if err != nil {
		t.Fatalf("serializeConfig failed: %v", err)
	}

	// Deserialize
	config2, err := deserializeConfig(data)
	if err != nil {
		t.Fatalf("deserializeConfig failed: %v", err)
	}

	// Compare
	if len(config2.Secrets) != len(config.Secrets) {
		t.Errorf("Expected %d secrets, got %d", len(config.Secrets), len(config2.Secrets))
	}

	for name, secret := range config.Secrets {
		if secret2, exists := config2.Secrets[name]; !exists {
			t.Errorf("Secret %s not found after deserialization", name)
		} else if string(secret) != string(secret2) { //nolint:gocritic // suggestion: !bytes.Equal(secret, secret2) -> Avoiding bytes' package.
			t.Errorf("Secret %s mismatch: expected %s, got %s", name, string(secret), string(secret2))
		}
	}
}

func BenchmarkGenerateTOTP(b *testing.B) {
	secret := testS3cret
	timestamp := time.Now().Unix()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := generateTOTP(secret, timestamp)
		if err != nil {
			b.Errorf("Fail to generate TOTP: %v", err)
		}
	}
}
