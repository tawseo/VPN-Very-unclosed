package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/tawseo/VPN-Very-unclosed/server/config"
	"github.com/tawseo/VPN-Very-unclosed/server/vpn"
)

func StatusCmd() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show server status",
		Long:  `Display current server status, connected clients, and statistics.`,
		Run: func(cmd *cobra.Command, args []string) {
			showStatus(configPath)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")

	return cmd
}

func showStatus(configPath string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	status, err := vpn.GetStatus(cfg)
	if err != nil {
		log.Fatalf("Failed to get status: %v", err)
	}

	fmt.Println("TorrentVPN Server Status")
	fmt.Println("========================")
	fmt.Printf("Status: %s\n", status.State)
	fmt.Printf("Uptime: %s\n", status.Uptime)
	fmt.Printf("Connected Clients: %d\n", status.ConnectedClients)
	fmt.Printf("Total Data Transfer: %s\n", formatBytes(status.TotalBytesTransferred))
	fmt.Printf("Active Tunnels: %d\n", status.ActiveTunnels)
	fmt.Println()

	if len(status.Clients) > 0 {
		fmt.Println("Connected Clients:")
		for _, client := range status.Clients {
			fmt.Printf("  • %s (%s) - %s transferred\n",
				client.Username,
				client.IPAddress,
				formatBytes(client.BytesTransferred))
		}
	}
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
