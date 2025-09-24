package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// Define const numbers
const ownerDirPermission = 0o700
const secretFilePermission = 0o600

// Config represents the application configuration
type Config struct {
	Secrets map[string][]byte `json:"secrets"`
}

// NewConfig creates a new empty configuration
func NewConfig() *Config {
	return &Config{
		Secrets: make(map[string][]byte),
	}
}

// getConfigPath returns the path to the configuration file
func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %v", err)
	}

	configDir := filepath.Join(homeDir, ".config", "gacli")
	if err := os.MkdirAll(configDir, ownerDirPermission); err != nil {
		return "", fmt.Errorf("failed to create config directory: %v", err)
	}

	return filepath.Join(configDir, "config.dat"), nil
}

// loadConfig loads the configuration from disk
func loadConfig(password []byte) (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	// If config file doesn't exist, return empty config
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 38
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return NewConfig(), nil
	}

	// Read encrypted config file
	// This line triggers G304, but it's already handled by getConfigPath().
	/* #nosec G304 */
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 38
	encryptedData, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	// Decrypt config data
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 38
	configData, err := decrypt(encryptedData, password)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt config (wrong password?): %v", err)
	}
	defer wipeBytes(configData)

	// Deserialize config
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 38
	config, err := deserializeConfig(configData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %v", err)
	}

	return config, nil
}

// saveConfig saves the configuration to disk
func saveConfig(config *Config, password []byte) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	// Serialize config
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 78
	configData, err := serializeConfig(config)
	if err != nil {
		return fmt.Errorf("failed to serialize config: %v", err)
	}
	defer wipeBytes(configData)

	// Encrypt config data
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 78
	encryptedData, err := encrypt(configData, password)
	if err != nil {
		return fmt.Errorf("failed to encrypt config: %v", err)
	}

	// Write to temporary file first (atomic operation)
	tempPath := configPath + ".tmp"
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 78
	if err := os.WriteFile(tempPath, encryptedData, secretFilePermission); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}

	// Atomic rename
	//nolint:govet // shadow: declaration of "err" shadows declaration at line 78
	if err := os.Rename(tempPath, configPath); err != nil {
		if cleanupErr := os.Remove(tempPath); cleanupErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to clean up temp file: %v\n", cleanupErr)
		}
		return fmt.Errorf("failed to save config: %v", err)
	}

	return nil
}

// addSecret adds a new secret to the configuration
func addSecret(name, secret string, password []byte) error {
	if err := validateSecret(secret); err != nil {
		return err
	}

	//nolint:govet // shadow: declaration of "err" shadows declaration at line 119
	config, err := loadConfig(password)
	if err != nil {
		return err
	}

	config.Secrets[name] = []byte(secret)

	return saveConfig(config, password)
}

// getSecret retrieves a secret from the configuration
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

// removeSecret removes a secret from the configuration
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

// listSecrets returns a list of all secret names
func listSecrets(password []byte) ([]string, error) {
	config, err := loadConfig(password)
	if err != nil {
		return nil, err
	}

	var names []string
	for name := range config.Secrets {
		names = append(names, name)
	}

	return names, nil
}
