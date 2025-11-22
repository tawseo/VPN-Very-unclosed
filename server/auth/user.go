package auth

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tawseo/VPN-Very-unclosed/server/config"
	"github.com/tawseo/VPN-Very-unclosed/server/crypto"
	"golang.org/x/crypto/ssh/terminal"
)

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	PasswordHash string   `json:"password_hash"`
	CertPath    string    `json:"cert_path"`
	KeyPath     string    `json:"key_path"`
	CreatedAt   time.Time `json:"created_at"`
	LastLogin   time.Time `json:"last_login"`
	Active      bool      `json:"active"`
}

type UserManager struct {
	config *config.Config
	dbPath string
}

func NewUserManager(cfg *config.Config) *UserManager {
	return &UserManager{
		config: cfg,
		dbPath: cfg.Security.UsersDB,
	}
}

func (um *UserManager) CreateUser(username, password string) (*User, error) {
	// Check if user already exists
	users, err := um.loadUsers()
	if err != nil {
		return nil, err
	}

	for _, u := range users {
		if u.Username == username {
			return nil, fmt.Errorf("user '%s' already exists", username)
		}
	}

	// Generate user ID
	userID, err := generateUserID()
	if err != nil {
		return nil, err
	}

	// Hash password
	salt, err := crypto.GenerateSalt()
	if err != nil {
		return nil, err
	}
	passwordHash := crypto.DeriveKey(password, salt)

	// Load CA certificate and key
	caCert, err := crypto.LoadCertificate(um.config.Security.CAFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA certificate: %w", err)
	}

	caKey, err := crypto.LoadPrivateKey(filepath.Join(um.config.Security.CertDir, "ca.key"))
	if err != nil {
		return nil, fmt.Errorf("failed to load CA key: %w", err)
	}

	// Generate client certificate
	clientCert, clientKey, err := crypto.GenerateClientCert(caCert, caKey, username)
	if err != nil {
		return nil, fmt.Errorf("failed to generate client certificate: %w", err)
	}

	// Save client certificate and key
	certPath := filepath.Join(um.config.Security.CertDir, fmt.Sprintf("%s.crt", username))
	keyPath := filepath.Join(um.config.Security.CertDir, fmt.Sprintf("%s.key", username))

	if err := crypto.SaveCertificate(clientCert, certPath); err != nil {
		return nil, fmt.Errorf("failed to save client certificate: %w", err)
	}

	if err := crypto.SavePrivateKey(clientKey, keyPath); err != nil {
		return nil, fmt.Errorf("failed to save client key: %w", err)
	}

	// Create user
	user := &User{
		ID:           userID,
		Username:     username,
		PasswordHash: fmt.Sprintf("%x:%x", salt, passwordHash),
		CertPath:     certPath,
		KeyPath:      keyPath,
		CreatedAt:    time.Now(),
		Active:       true,
	}

	users = append(users, user)
	if err := um.saveUsers(users); err != nil {
		return nil, err
	}

	return user, nil
}

func (um *UserManager) ListUsers() ([]*User, error) {
	return um.loadUsers()
}

func (um *UserManager) DeleteUser(username string) error {
	users, err := um.loadUsers()
	if err != nil {
		return err
	}

	var found bool
	var updatedUsers []*User

	for _, u := range users {
		if u.Username == username {
			found = true
			// Delete certificate files
			os.Remove(u.CertPath)
			os.Remove(u.KeyPath)
		} else {
			updatedUsers = append(updatedUsers, u)
		}
	}

	if !found {
		return fmt.Errorf("user '%s' not found", username)
	}

	return um.saveUsers(updatedUsers)
}

func (um *UserManager) ExportUser(username, password, outputPath string) error {
	users, err := um.loadUsers()
	if err != nil {
		return err
	}

	var user *User
	for _, u := range users {
		if u.Username == username {
			user = u
			break
		}
	}

	if user == nil {
		return fmt.Errorf("user '%s' not found", username)
	}

	// Load certificates
	caCert, err := os.ReadFile(um.config.Security.CAFile)
	if err != nil {
		return fmt.Errorf("failed to read CA certificate: %w", err)
	}

	userCert, err := os.ReadFile(user.CertPath)
	if err != nil {
		return fmt.Errorf("failed to read user certificate: %w", err)
	}

	userKey, err := os.ReadFile(user.KeyPath)
	if err != nil {
		return fmt.Errorf("failed to read user key: %w", err)
	}

	// Create CTRU file
	ctru := &CTRUFile{
		Version:  "1.0",
		Username: username,
		UserID:   user.ID,
		Server: ServerInfo{
			Host: "",  // To be filled by user
			Port: um.config.Network.Port,
		},
		Certificates: CertificateBundle{
			CA:      string(caCert),
			Cert:    string(userCert),
			Key:     string(userKey),
		},
		CreatedAt: time.Now(),
	}

	// Serialize to JSON
	data, err := json.Marshal(ctru)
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

func (um *UserManager) loadUsers() ([]*User, error) {
	// Create database directory if it doesn't exist
	dbDir := filepath.Dir(um.dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Check if database file exists
	if _, err := os.Stat(um.dbPath); os.IsNotExist(err) {
		return []*User{}, nil
	}

	data, err := os.ReadFile(um.dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read users database: %w", err)
	}

	var users []*User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, fmt.Errorf("failed to parse users database: %w", err)
	}

	return users, nil
}

func (um *UserManager) saveUsers(users []*User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal users: %w", err)
	}

	if err := os.WriteFile(um.dbPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write users database: %w", err)
	}

	return nil
}

func generateUserID() (string, error) {
	b, err := crypto.GenerateRandomBytes(16)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

func PromptPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	password, err := terminal.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(password), nil
}
