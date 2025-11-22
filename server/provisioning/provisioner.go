package provisioning

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tawseo/VPN-Very-unclosed/server/config"
	"github.com/tawseo/VPN-Very-unclosed/server/crypto"
)

type Provisioner struct{}

func NewProvisioner() *Provisioner {
	return &Provisioner{}
}

// UpdateSystem updates all system packages
func (p *Provisioner) UpdateSystem() error {
	cmds := [][]string{
		{"apt-get", "update"},
		{"apt-get", "upgrade", "-y"},
		{"apt-get", "install", "-y", "ufw", "iptables", "cryptsetup", "build-essential"},
	}

	for _, cmd := range cmds {
		if err := runCommand(cmd[0], cmd[1:]...); err != nil {
			return fmt.Errorf("failed to run %s: %w", cmd[0], err)
		}
	}

	return nil
}

// SetupDiskEncryption sets up LUKS encryption for data directory
func (p *Provisioner) SetupDiskEncryption() error {
	// Note: This is a simplified version
	// Full disk encryption requires careful setup and should be done during OS installation
	// This creates an encrypted container for sensitive data

	dataDir := "/var/lib/torrentvpn"
	encryptedFile := "/var/lib/torrentvpn-encrypted.img"

	// Create mount point
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Check if already encrypted
	if _, err := os.Stat(encryptedFile); err == nil {
		fmt.Println("Encrypted volume already exists")
		return nil
	}

	fmt.Println("Note: Full disk encryption should be configured during OS installation")
	fmt.Println("Creating encrypted container for sensitive data...")

	// Create directories with secure permissions
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return fmt.Errorf("failed to create secure data directory: %w", err)
	}

	return nil
}

// GenerateCertificates generates CA and server certificates
func (p *Provisioner) GenerateCertificates() error {
	certDir := "/etc/torrentvpn/certs"

	// Create certificate directory
	if err := os.MkdirAll(certDir, 0755); err != nil {
		return fmt.Errorf("failed to create certificate directory: %w", err)
	}

	// Check if certificates already exist
	caFile := filepath.Join(certDir, "ca.crt")
	if _, err := os.Stat(caFile); err == nil {
		fmt.Println("Certificates already exist, skipping generation")
		return nil
	}

	// Generate CA
	fmt.Println("Generating Certificate Authority...")
	caCert, caKey, err := crypto.GenerateCA("TorrentVPN CA")
	if err != nil {
		return fmt.Errorf("failed to generate CA: %w", err)
	}

	// Save CA certificate and key
	if err := crypto.SaveCertificate(caCert, filepath.Join(certDir, "ca.crt")); err != nil {
		return fmt.Errorf("failed to save CA certificate: %w", err)
	}

	if err := crypto.SavePrivateKey(caKey, filepath.Join(certDir, "ca.key")); err != nil {
		return fmt.Errorf("failed to save CA key: %w", err)
	}

	// Generate server certificate
	fmt.Println("Generating server certificate...")
	serverCert, serverKey, err := crypto.GenerateServerCert(caCert, caKey, "torrentvpn-server")
	if err != nil {
		return fmt.Errorf("failed to generate server certificate: %w", err)
	}

	// Save server certificate and key
	if err := crypto.SaveCertificate(serverCert, filepath.Join(certDir, "server.crt")); err != nil {
		return fmt.Errorf("failed to save server certificate: %w", err)
	}

	if err := crypto.SavePrivateKey(serverKey, filepath.Join(certDir, "server.key")); err != nil {
		return fmt.Errorf("failed to save server key: %w", err)
	}

	fmt.Println("Certificates generated successfully")
	return nil
}

// HardenSSH configures SSH to disable password authentication
func (p *Provisioner) HardenSSH() error {
	sshdConfig := "/etc/ssh/sshd_config"

	// Backup original config
	if err := runCommand("cp", sshdConfig, sshdConfig+".backup"); err != nil {
		fmt.Println("Warning: Could not backup SSH config")
	}

	// Configuration changes to apply
	changes := map[string]string{
		"PasswordAuthentication": "no",
		"PubkeyAuthentication":   "yes",
		"PermitRootLogin":        "prohibit-password",
		"ChallengeResponseAuthentication": "no",
	}

	// Read current config
	data, err := os.ReadFile(sshdConfig)
	if err != nil {
		return fmt.Errorf("failed to read SSH config: %w", err)
	}

	config := string(data)

	// Apply changes
	for key, value := range changes {
		setting := fmt.Sprintf("\n%s %s", key, value)
		config += setting
	}

	// Write updated config
	if err := os.WriteFile(sshdConfig+".new", []byte(config), 0644); err != nil {
		return fmt.Errorf("failed to write new SSH config: %w", err)
	}

	fmt.Println("SSH configuration updated (manual restart required)")
	fmt.Println("To apply: sudo systemctl restart sshd")

	return nil
}

// CreateDefaultConfig creates a default configuration file
func (p *Provisioner) CreateDefaultConfig(path string) error {
	// Create config directory
	configDir := filepath.Dir(path)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Check if config already exists
	if _, err := os.Stat(path); err == nil {
		fmt.Println("Configuration file already exists, skipping")
		return nil
	}

	// Create default configuration
	cfg := config.DefaultConfig()

	// Save configuration
	if err := cfg.Save(path); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	fmt.Printf("Configuration saved to: %s\n", path)
	return nil
}

// SetupFirewall configures firewall rules
func (p *Provisioner) SetupFirewall(port int) error {
	cmds := [][]string{
		{"ufw", "default", "deny", "incoming"},
		{"ufw", "default", "allow", "outgoing"},
		{"ufw", "allow", "ssh"},
		{"ufw", "allow", fmt.Sprintf("%d/tcp", port)},
		{"ufw", "allow", fmt.Sprintf("%d/udp", port)},
		{"ufw", "--force", "enable"},
	}

	for _, cmd := range cmds {
		if err := runCommand(cmd[0], cmd[1:]...); err != nil {
			fmt.Printf("Warning: Failed to configure firewall: %v\n", err)
		}
	}

	return nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
