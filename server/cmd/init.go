package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/tawseo/VPN-Very-unclosed/server/provisioning"
)

func InitCmd() *cobra.Command {
	var (
		configPath string
		diskEncrypt bool
		autoUpdate bool
	)

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize server configuration",
		Long:  `Initialize the TorrentVPN server with security hardening, certificates, and encryption.`,
		Run: func(cmd *cobra.Command, args []string) {
			runInit(configPath, diskEncrypt, autoUpdate)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")
	cmd.Flags().BoolVarP(&diskEncrypt, "encrypt-disk", "e", true, "Enable full disk encryption")
	cmd.Flags().BoolVarP(&autoUpdate, "auto-update", "u", true, "Enable automatic system updates")

	return cmd
}

func runInit(configPath string, diskEncrypt, autoUpdate bool) {
	log.Println("Initializing TorrentVPN Server...")

	provisioner := provisioning.NewProvisioner()

	// Update system
	if autoUpdate {
		log.Println("Updating system packages...")
		if err := provisioner.UpdateSystem(); err != nil {
			log.Fatalf("Failed to update system: %v", err)
		}
	}

	// Setup disk encryption
	if diskEncrypt {
		log.Println("Setting up full disk encryption (LUKS)...")
		if err := provisioner.SetupDiskEncryption(); err != nil {
			log.Fatalf("Failed to setup disk encryption: %v", err)
		}
	}

	// Generate certificates
	log.Println("Generating SSL/TLS certificates...")
	if err := provisioner.GenerateCertificates(); err != nil {
		log.Fatalf("Failed to generate certificates: %v", err)
	}

	// Disable password authentication
	log.Println("Hardening SSH configuration...")
	if err := provisioner.HardenSSH(); err != nil {
		log.Fatalf("Failed to harden SSH: %v", err)
	}

	// Create default configuration
	log.Println("Creating configuration file...")
	if err := provisioner.CreateDefaultConfig(configPath); err != nil {
		log.Fatalf("Failed to create configuration: %v", err)
	}

	fmt.Println("\n✓ Server initialization complete!")
	fmt.Println("\nNext steps:")
	fmt.Println("  1. Create users: torrentvpn-server user create <username>")
	fmt.Println("  2. Start server: torrentvpn-server start")
}
