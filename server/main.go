package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tawseo/VPN-Very-unclosed/server/cmd"
)

var version = "0.1.0"

func main() {
	rootCmd := &cobra.Command{
		Use:   "torrentvpn-server",
		Short: "TorrentVPN Server - Decentralized VPN alternative",
		Long:  `Server component for TorrentVPN, a VPN alternative based on torrent protocol.`,
		Version: version,
	}

	rootCmd.AddCommand(cmd.StartCmd())
	rootCmd.AddCommand(cmd.InitCmd())
	rootCmd.AddCommand(cmd.UserCmd())
	rootCmd.AddCommand(cmd.StatusCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
