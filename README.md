# gacli - Modern TOTP Authenticator

A secure, ultra-lightweight TOTP (Time-based One-Time Password) authenticator designed for embedded systems and air-gapped environments. Perfect for port knocking, automated authentication, and backup 2FA scenarios. Based on [arcanericky/ga-cmd](https://github.com/arcanericky/ga-cmd).

## Legacy Version

The original C implementation is available in the [`legacy`](https://github.com/f4llc0nn/gacli/tree/legacy) branch.

## Platform Support

| Platform | Architecture | Status | Use Case |
| --- | --- | --- | --- |
| **Linux** | x86_64, ARM64, MIPS, MIPSLE | ✅ Full Support | Servers, embedded systems |
| **OpenWRT** | MIPS, MIPSLE | ✅ Optimized | Routers, IoT devices |
| **MikroTik** | ARM, x86_64 | ✅ Tested | RouterOS systems |
| **pfSense** | x86_64, ARM64 | ✅ Compatible | Firewall appliances |
| **FreeBSD** | x86_64, ARM64 | ✅ Native | BSD systems |
| **OpenBSD** | x86_64, ARM64 | ✅ Native | Security-focused systems |
| **macOS** | x86_64, ARM64 (Apple Silicon) | ✅ Native | Development, automation |
| **Windows** | x86_64, ARM64 | ✅ Native | Cross-platform workflows |

## Key Features

- **Zero dependencies**: Static binary, no external libraries
- **Multiple secrets**: Encrypted storage with AES-256-GCM
- **Air-gapped operation**: No network connectivity required
- **Script-friendly**: One-liner output for automation
- **Cross-platform**: Native builds for 10+ platforms
- **Secure by design**: PBKDF2 key derivation, secure memory handling

## Quick Start

### Installation

Download and extract the [latest release](https://github.com/f4llc0nn/gacli/releases) for your platform.

### Basic Usage

`gacli` provides a simple and intuitive command-line interface for managing your TOTP secrets.

```shell
gacli add github JBSWY3DPEHPK3PXP # Add a New Secret
gacli github        # Generate and display a TOTP Code
gacli list          # List All Secrets
gacli remove github # Remove a Secret
gacli help          # Get Help (-h or --help also works)
gacli version       # Display version (-v or --version also works)
```

## Use Cases & Examples

### Core Use Cases

**Port Knocking:**
```shell
#!/bin/bash
TOTP_CODE=$(gacli my-server-portknock)
HALF1=${TOTP_CODE:0:3}
HALF2=${TOTP_CODE: -3}
BASE_PORT1=21000
BASE_PORT2=22000
PORT1=$(( $BASE_PORT + $HALF1 ))
PORT2=$(( $BASE_PORT + $HALF2 ))
nmap -p $PORT1,$PORT2 target.example.com
```

**API Authentication:**
```shell
#!/bin/bash
OTP=$(gacli production-api)
curl -H "X-OTP: $OTP" https://api.example.com/deploy
```

**Google Authenticator Backup:**
```shell
# Add your Google Authenticator secrets as backup
gacli add google-github JBSWY3DPEHPK3PXP
gacli add google-aws ABCDEFGHIJKLMNOP
gacli google-github  # Generate same code as Google Authenticator
```

### Advanced Use Cases

**1. Backup SSH Key Generation:**
```shell
#!/bin/bash
# Generate temporary SSH keys with TOTP-based names
TEMP_KEY_ID=$(gacli temp-ssh-key)
ssh-keygen -t ed25519 -f ~/.ssh/temp_${TEMP_KEY_ID} -N ""
echo "Temporary key: ~/.ssh/temp_${TEMP_KEY_ID}"
```

**2. File Synchronization with Temporal Encryption:**
```shell
#!/bin/bash
# Add temporal component to file encryption
SYNC_KEY="mypassword$(gacli sync-key)"
gpg --batch --yes --passphrase="$SYNC_KEY" -c important_file.txt
rsync important_file.txt.gpg remote:/backup/
```

**3. Rate Limiting with TOTP Windows:**
```shell
#!/bin/bash
# Reset rate limits every TOTP window (30 seconds)
CURRENT_WINDOW=$(gacli rate-limiter)
if [ "$LAST_WINDOW" != "$CURRENT_WINDOW" ]; then
    ATTEMPT_COUNT=0
    echo "Rate limit reset for window: $CURRENT_WINDOW"
fi
```

**4. Database Password Rotation:**
```shell
#!/bin/bash
# Automatic database password rotation
NEW_PASSWORD="db_$(gacli db-rotation)_$(date +%Y%m)"
mysql -u admin -p"$OLD_PASSWORD" -e "SET PASSWORD = PASSWORD('$NEW_PASSWORD')"
echo "Database password rotated to: $NEW_PASSWORD"
```

**5. Container Authentication:**
```shell
#!/bin/bash
# Docker container tags with TOTP authentication
CONTAINER_TAG="app:$(gacli container-auth)"
docker build -t "$CONTAINER_TAG" .
docker push registry.example.com/"$CONTAINER_TAG"
```

**6. Backup Verification:**
```shell
#!/bin/bash
# Verify backup integrity with TOTP checksums
BACKUP_HASH=$(gacli backup-verify)
EXPECTED_HASH=$(sha256sum backup.tar.gz | cut -d' ' -f1 | tail -c 7)
if [ "$BACKUP_HASH" = "$EXPECTED_HASH" ]; then
    echo "Backup integrity verified"
fi
```

**7. Network Segmentation:**
```shell
#!/bin/bash
# Dynamic VLAN assignment based on TOTP
VLAN_ID=$(gacli network-segment)
VLAN_NUM=$((100 + (VLAN_ID % 50)))  # VLANs 100-149
ip link add link eth0 name eth0.$VLAN_NUM type vlan id $VLAN_NUM
```

**8. Scheduled Task Validation:**
```shell
#!/bin/bash
# Ensure cron jobs only run at specific times
EXPECTED_CODE=$(gacli cron-validator)
CURRENT_HOUR=$(date +%H)
if [ "$CURRENT_HOUR" = "02" ] && [ "$EXPECTED_CODE" ]; then
    /usr/local/bin/critical-backup.sh
fi
```

**9. Internal API Session Tokens:**
```shell
#!/bin/bash
# Generate session tokens for internal APIs
SESSION_TOKEN="internal_$(gacli api-session)_$(hostname)"
curl -H "X-Session-Token: $SESSION_TOKEN" http://internal-api/data
```

**10. Production Deployment Gates:**
```shell
#!/bin/bash
# Extra security layer for production deployments
DEPLOY_CODE=$(gacli production-deploy)
echo "Enter deployment code from gacli:"
read USER_CODE
if [ "$USER_CODE" = "$DEPLOY_CODE" ]; then
    kubectl apply -f production-deployment.yaml
    echo "Production deployment authorized"
else
    echo "Invalid deployment code. Deployment cancelled."
    exit 1
fi
```

## Building from Source

For detailed instructions on how to clone the repository, install dependencies, and build the project, please see the [INSTALL.md](INSTALL.md) file.

### Local CI Validation

To ensure your changes meet the project's quality standards and will pass the GitHub Actions CI, you can run the full suite of local validation checks:

```shell
make ci-local
```

This command will run tests, linting, and security scans, providing you with the same level of confidence as the automated CI pipeline.

## Security Considerations

- **Air-gapped environments**: No network connectivity required
- **Encrypted storage**: All secrets encrypted with AES-256-GCM
- **Secure key derivation**: PBKDF2 with 100,000 iterations
- **Memory protection**: Sensitive data wiped from memory after use
- **Cross-platform compatibility**: Consistent behavior across all platforms

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see the [LICENSE](LICENSE) file.

---

For version history and detailed changes, see [CHANGELOG.md](CHANGELOG.md)
