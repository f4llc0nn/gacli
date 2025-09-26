package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// Define const numbers.
const (
	ownerDirPermission   = 0o700
	secretFilePermission = 0o600
)

// Config represents the application configuration.
type Config struct {
	Secrets map[string][]byte `json:"secrets"`
}

// NewConfig creates a new empty configuration.
func NewConfig() *Config {
	return &Config{
		Secrets: make(map[string][]byte),
	}
}

// getConfigPath returns the path to the configuration file.
func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "gacli")
	if err := os.MkdirAll(configDir, ownerDirPermission); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(configDir, "config.dat"), nil
}

// loadConfig loads the configuration from disk.
func loadConfig(password []byte) (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	// If config file doesn't exist, return empty config
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 44
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return NewConfig(), nil
	}

	// Read encrypted config file
	// This line triggers G304, but it's already handled by getConfigPath().
	/* #nosec G304 */
	encryptedData, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Decrypt config data
	configData, err := decrypt(encryptedData, password)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt config (wrong password?): %w", err)
	}
	defer wipeBytes(configData)

	// Deserialize config
	config, err := deserializeConfig(configData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return config, nil
}

// saveConfig saves the configuration to disk.
func saveConfig(config *Config, password []byte) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	// Serialize config.
	configData, err := serializeConfig(config)
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}
	defer wipeBytes(configData)

	// Encrypt config data.
	encryptedData, err := encrypt(configData, password)
	if err != nil {
		return fmt.Errorf("failed to encrypt config: %w", err)
	}

	// Write to temporary file first (atomic operation).
	tempPath := configPath + ".tmp"
	if err := os.WriteFile(tempPath, encryptedData, secretFilePermission); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, configPath); err != nil {
		if cleanupErr := os.Remove(tempPath); cleanupErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to clean up temp file: %v\n", cleanupErr)
		}
		return fmt.Errorf("failed to save config: %w", err)
	}

	return nil
}

// addSecret adds a new secret to the configuration.
func addSecret(name, secret string, password []byte) error {
	if err := validateSecret(secret); err != nil {
		return err
	}

	config, err := loadConfig(password)
	if err != nil {
		return err
	}

	config.Secrets[name] = []byte(secret)

	return saveConfig(config, password)
}

// getSecret retrieves a secret from the configuration.
func getSecret(name string, password []byte) (string, error) {
	config, err := loadConfig(password)
	if err != nil {
		return "", err
	}

	secret, exists := config.Secrets[name]
	if !exists {
		return "", fmt.Errorf("secret '%s' not found", name)
	}

	return string(secret), nil
}

// removeSecret removes a secret from the configuration.
func removeSecret(name string, password []byte) error {
	config, err := loadConfig(password)
	if err != nil {
		return err
	}

	if _, exists := config.Secrets[name]; !exists {
		return fmt.Errorf("secret '%s' not found", name)
	}

	// Wipe the secret data before deleting
	if secret, exists := config.Secrets[name]; exists {
		wipeBytes(secret)
	}
	delete(config.Secrets, name)

	return saveConfig(config, password)
}

// listSecrets returns a list of all secret names.
func listSecrets(password []byte) ([]string, error) {
	config, err := loadConfig(password)
	if err != nil {
		return nil, err
	}

	// Pre-allocate the slice based on the number of secrets.
	names := make([]string, 0, len(config.Secrets))
	for name := range config.Secrets {
		names = append(names, name)
	}

	return names, nil
}
