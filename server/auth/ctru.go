package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/tawseo/VPN-Very-unclosed/server/crypto"
)

// CTRUFile represents a Credential Torrent Remote User file
// File extension: .ctru
// Encrypted with user password using Argon2id + AES-256-GCM
type CTRUFile struct {
	Version      string            `json:"version"`
	Username     string            `json:"username"`
	UserID       string            `json:"user_id"`
	Server       ServerInfo        `json:"server"`
	Certificates CertificateBundle `json:"certificates"`
	CreatedAt    time.Time         `json:"created_at"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type ServerInfo struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type CertificateBundle struct {
	CA   string `json:"ca"`
	Cert string `json:"cert"`
	Key  string `json:"key"`
}

// ExportCTRU creates an encrypted CTRU file
func ExportCTRU(ctru *CTRUFile, password, outputPath string) error {
	// Serialize to JSON
	data, err := json.MarshalIndent(ctru, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal CTRU: %w", err)
	}

	// Encrypt with password
	encrypted, err := crypto.EncryptWithPassword(data, password)
	if err != nil {
		return fmt.Errorf("failed to encrypt CTRU: %w", err)
	}

	// Save to file
	if err := os.WriteFile(outputPath, encrypted, 0600); err != nil {
		return fmt.Errorf("failed to write CTRU file: %w", err)
	}

	return nil
}

// ImportCTRU decrypts and loads a CTRU file
func ImportCTRU(inputPath, password string) (*CTRUFile, error) {
	// Read encrypted file
	encrypted, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read CTRU file: %w", err)
	}

	// Decrypt with password
	data, err := crypto.DecryptWithPassword(encrypted, password)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt CTRU (wrong password?): %w", err)
	}

	// Parse JSON
	var ctru CTRUFile
	if err := json.Unmarshal(data, &ctru); err != nil {
		return nil, fmt.Errorf("failed to parse CTRU: %w", err)
	}

	// Validate version
	if ctru.Version != "1.0" {
		return nil, fmt.Errorf("unsupported CTRU version: %s", ctru.Version)
	}

	return &ctru, nil
}

// ValidateCTRU validates the contents of a CTRU file
func ValidateCTRU(ctru *CTRUFile) error {
	if ctru.Username == "" {
		return fmt.Errorf("missing username")
	}

	if ctru.UserID == "" {
		return fmt.Errorf("missing user ID")
	}

	if ctru.Server.Host == "" {
		return fmt.Errorf("missing server host")
	}

	if ctru.Server.Port == 0 {
		return fmt.Errorf("missing server port")
	}

	if ctru.Certificates.CA == "" {
		return fmt.Errorf("missing CA certificate")
	}

	if ctru.Certificates.Cert == "" {
		return fmt.Errorf("missing user certificate")
	}

	if ctru.Certificates.Key == "" {
		return fmt.Errorf("missing user key")
	}

	return nil
}

// SaveCertificates extracts and saves certificates from CTRU to disk
func (c *CTRUFile) SaveCertificates(certDir string) error {
	if err := os.MkdirAll(certDir, 0755); err != nil {
		return fmt.Errorf("failed to create certificate directory: %w", err)
	}

	// Save CA certificate
	caPath := fmt.Sprintf("%s/ca.crt", certDir)
	if err := os.WriteFile(caPath, []byte(c.Certificates.CA), 0644); err != nil {
		return fmt.Errorf("failed to save CA certificate: %w", err)
	}

	// Save user certificate
	certPath := fmt.Sprintf("%s/%s.crt", certDir, c.Username)
	if err := os.WriteFile(certPath, []byte(c.Certificates.Cert), 0644); err != nil {
		return fmt.Errorf("failed to save user certificate: %w", err)
	}

	// Save user key
	keyPath := fmt.Sprintf("%s/%s.key", certDir, c.Username)
	if err := os.WriteFile(keyPath, []byte(c.Certificates.Key), 0600); err != nil {
		return fmt.Errorf("failed to save user key: %w", err)
	}

	return nil
}
