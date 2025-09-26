package main

import (
	"os"
	"sort"
)

// Version Control.
const version = "v2025.09.26-2152"

func main() {
	if len(os.Args) < 2 { //nolint:mnd // const value
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		handleAdd()
	case "remove", "rm":
		handleRemove()
	case "list", "ls":
		handleList()
	case "version", "-v", "--version":
		println("gacli", version) //nolint:forbidigo // Legit use.
	case "help", "-h", "--help":
		printUsage()
	default:
		// Default: generate TOTP for the given name.
		handleGenerate(command)
	}
}

func printUsage() {
	fprintf(os.Stderr, `gacli %s - Secure TOTP authenticator for embedded systems

Usage:
  gacli <name>              Generate TOTP code for 'name'
  gacli add <name> <secret> Add new TOTP secret
  gacli remove <name>       Remove TOTP secret
  gacli list                List all secret names
  gacli version             Show version
  gacli help                Show this help

Examples:
  gacli github              # Generate code for 'github'
  gacli add work JBSWY3DP   # Add secret for 'work'
  gacli list                # List all configured secrets

Configuration is stored encrypted in ~/.gacli.enc
`, version)
}

func handleGenerate(name string) {
	password, err := getPassword()
	if err != nil {
		fprintf(os.Stderr, "Error reading password: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	secret, err := getSecret(name, password)
	if err != nil {
		fprintf(os.Stderr, "Error: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	code, err := generateCurrentTOTP(secret)
	if err != nil {
		fprintf(os.Stderr, "Error generating TOTP: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	printf("%s\n", code)
	wipeBytes(password)
}

func handleAdd() {
	if len(os.Args) < 4 { //nolint:mnd // const value
		fprintf(os.Stderr, "Usage: gacli add <name> <secret>\n")
		os.Exit(1)
	}

	name := os.Args[2]
	secret := os.Args[3]

	password, err := getPassword()
	if err != nil {
		fprintf(os.Stderr, "Error reading password: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	if err := addSecret(name, secret, password); err != nil {
		fprintf(os.Stderr, "Error: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	printf("Secret '%s' added successfully\n", name)
	wipeBytes(password)
}

func handleRemove() {
	if len(os.Args) < 3 { //nolint:mnd // const value
		fprintf(os.Stderr, "Usage: gacli remove <name>\n")
		os.Exit(1)
	}

	name := os.Args[2]

	password, err := getPassword()
	if err != nil {
		fprintf(os.Stderr, "Error reading password: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	if err := removeSecret(name, password); err != nil {
		fprintf(os.Stderr, "Error: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	printf("Secret '%s' removed successfully\n", name)
	wipeBytes(password)
}

func handleList() {
	password, err := getPassword()
	if err != nil {
		fprintf(os.Stderr, "Error reading password: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	names, err := listSecrets(password)
	if err != nil {
		fprintf(os.Stderr, "Error: %s\n", err.Error())
		wipeBytes(password)
		os.Exit(1)
	}

	if len(names) == 0 {
		printf("No secrets configured\n")
		wipeBytes(password)
		return
	}

	// Sort names for consistent output
	sort.Strings(names)

	printf("Configured secrets:\n")
	for _, name := range names {
		printf("  %s\n", name)
	}
	wipeBytes(password)
}
