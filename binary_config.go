package main

import (
	"encoding/binary"
	"fmt"
)

//nolint:mnd // Define the maximum number of secrets
const maxSecrets int = (4294967295 / 2)

// Define secret size in bytes.
const secretSize = 4

// serializeConfig converts a Config to binary format.
func serializeConfig(config *Config) ([]byte, error) {
	var data []byte

	// Write number of secrets (4 bytes)
	numSecrets := len(config.Secrets)
	if numSecrets < 0 {
		return nil, fmt.Errorf("numSecrets must be non-negative")
	}
	if numSecrets > maxSecrets {
		return nil, fmt.Errorf("numSecrets out of range")
	}
	secretCountBytes := make([]byte, secretSize)
	binary.LittleEndian.PutUint32(secretCountBytes, uint32(numSecrets))
	data = append(data, secretCountBytes...)

	// Write each secret
	for name, secret := range config.Secrets {
		// Write name length (secretSize bytes)
		nameLen := len(name)
		if nameLen < 0 {
			return nil, fmt.Errorf("nameLen must be non-negative")
		}
		if nameLen > maxSecrets {
			return nil, fmt.Errorf("nameLen out of range")
		}
		nameLenBytes := make([]byte, secretSize)
		binary.LittleEndian.PutUint32(nameLenBytes, uint32(nameLen))
		data = append(data, nameLenBytes...)

		// Write name
		data = append(data, []byte(name)...)

		// Write secret length (4 bytes)
		secretLen := len(secret)
		if secretLen < 0 {
			return nil, fmt.Errorf("secretLen must be non-negative")
		}
		if secretLen > maxSecrets {
			return nil, fmt.Errorf("secretLen out of range")
		}
		secretLenBytes := make([]byte, secretSize)
		binary.LittleEndian.PutUint32(secretLenBytes, uint32(secretLen))
		data = append(data, secretLenBytes...)

		// Write secret
		data = append(data, secret...)
	}

	return data, nil
}

// deserializeConfig converts binary data back to a Config.
func deserializeConfig(data []byte) (*Config, error) {
	if len(data) < secretSize {
		return nil, fmt.Errorf("invalid config data: too short")
	}

	config := NewConfig()
	offset := 0

	// Read number of secrets
	if offset+4 > len(data) {
		return nil, fmt.Errorf("invalid config data: cannot read secret count")
	}
	numSecrets := binary.LittleEndian.Uint32(data[offset : offset+4])
	offset += 4

	// Read each secret
	for i := uint32(0); i < numSecrets; i++ {
		// Read name length
		if offset+4 > len(data) {
			return nil, fmt.Errorf("invalid config data: cannot read name length for secret %d", i)
		}
		nameLen := binary.LittleEndian.Uint32(data[offset : offset+secretSize])
		offset += secretSize

		// Read name
		if offset+int(nameLen) > len(data) {
			return nil, fmt.Errorf("invalid config data: cannot read name for secret %d", i)
		}
		name := string(data[offset : offset+int(nameLen)])
		offset += int(nameLen)

		// Read secret length
		if offset+4 > len(data) {
			return nil, fmt.Errorf("invalid config data: cannot read secret length for secret %d", i)
		}
		secretLen := binary.LittleEndian.Uint32(data[offset : offset+secretSize])
		offset += secretSize

		// Read secret
		if offset+int(secretLen) > len(data) {
			return nil, fmt.Errorf("invalid config data: cannot read secret data for secret %d", i)
		}
		secret := make([]byte, secretLen)
		_ = copy(secret, data[offset:offset+int(secretLen)])
		offset += int(secretLen)

		config.Secrets[name] = secret
	}

	return config, nil
}
