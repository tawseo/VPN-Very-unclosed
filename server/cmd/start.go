package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/tawseo/VPN-Very-unclosed/server/vpn"
	"github.com/tawseo/VPN-Very-unclosed/server/config"
)

func StartCmd() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start the TorrentVPN server",
		Long:  `Start the TorrentVPN server and begin accepting client connections.`,
		Run: func(cmd *cobra.Command, args []string) {
			runServer(configPath)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")

	return cmd
}

func runServer(configPath string) {
	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting TorrentVPN Server v%s", cfg.Version)
	log.Printf("Network: %s", cfg.Network.TunnelInterface)
	log.Printf("Port: %d", cfg.Network.Port)

	// Initialize VPN server
	server, err := vpn.NewServer(cfg)
	if err != nil {
		log.Fatalf("Failed to create VPN server: %v", err)
	}

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Println("TorrentVPN server is running...")
	log.Println("Waiting for client connections...")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down server...")
	server.Stop()
	log.Println("Server stopped")
}
