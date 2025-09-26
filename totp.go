package main

import (
	"crypto/hmac"
	// This line triggers G505, but it's a false positive. To maintain TOTP compatibility, we need SHA1.
	/* #nosec G505 */
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"strings"
	"time"
)

//nolint:mnd // Define the counterLimit (half of uint64)
const counterLimit uint64 = (18446744073709551615 / 2)

// TOTP generates a Time-based One-Time Password.
// Implements RFC 6238 with minimal dependencies.
func generateTOTP(secret string, timestamp int64) (string, error) {
	// Normalize secret (remove spaces, convert to uppercase).
	secret = strings.ToUpper(strings.ReplaceAll(secret, " ", ""))

	//nolint:mnd // Add padding if needed for base32
	if len(secret)%8 != 0 {
		secret += strings.Repeat("=", 8-len(secret)%8)
	}

	// Decode base32 secret.
	key, err := base32.StdEncoding.DecodeString(secret)
	if err != nil {
		return "", newError("invalid secret: " + err.Error())
	}

	//nolint:mnd // Calculate time counter (30-second intervals)
	counter := timestamp / 30

	// Ensure counter is within uint64 range.
	if counter < 0 {
		return "", newError("counter must be non-negative")
	}
	if uint64(counter) > counterLimit {
		return "", newError("counter out of range")
	}

	buf := make([]byte, 8) //nolint:mnd // Convert counter to 8-byte big-endian
	binary.BigEndian.PutUint64(buf, uint64(counter))

	// Calculate HMAC-SHA1.
	h := hmac.New(sha1.New, key)
	h.Write(buf)
	hash := h.Sum(nil)

	offset := hash[19] & 0x0f                                           //nolint:mnd // Dynamic truncation (RFC 4226)
	code := binary.BigEndian.Uint32(hash[offset:offset+4]) & 0x7fffffff //nolint:mnd // Dynamic truncation (RFC 4226)

	otp := code % 1000000 //nolint:mnd // Generate 6-digit code

	return sprintf("%06d", int(otp)), nil
}

// GenerateCurrentTOTP generates TOTP for current time.
func generateCurrentTOTP(secret string) (string, error) {
	return generateTOTP(secret, time.Now().Unix())
}

// ValidateSecret checks if a secret is valid base32.
func validateSecret(secret string) error {
	secret = strings.ToUpper(strings.ReplaceAll(secret, " ", ""))
	if len(secret) < 16 { //nolint:mnd // const value
		return newError("secret too short (minimum 16 characters)")
	}

	//nolint:mnd // Add padding if needed
	if len(secret)%8 != 0 {
		secret += strings.Repeat("=", 8-len(secret)%8)
	}

	_, err := base32.StdEncoding.DecodeString(secret)
	if err != nil {
		return newError("invalid base32 secret: " + err.Error())
	}

	return nil
}

// Simple error type to avoid fmt.Errorf.
type simpleError struct {
	msg string
}

func (e simpleError) Error() string {
	return e.msg
}

func newError(msg string) error {
	return simpleError{msg: msg}
}
