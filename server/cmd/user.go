package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/tawseo/VPN-Very-unclosed/server/auth"
	"github.com/tawseo/VPN-Very-unclosed/server/config"
)

func UserCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Manage VPN users",
		Long:  `Create, list, and delete VPN users.`,
	}

	cmd.AddCommand(createUserCmd())
	cmd.AddCommand(listUsersCmd())
	cmd.AddCommand(deleteUserCmd())
	cmd.AddCommand(exportUserCmd())

	return cmd
}

func createUserCmd() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "create <username>",
		Short: "Create a new VPN user",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			username := args[0]
			createUser(configPath, username)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")

	return cmd
}

func listUsersCmd() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all VPN users",
		Run: func(cmd *cobra.Command, args []string) {
			listUsers(configPath)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")

	return cmd
}

func deleteUserCmd() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "delete <username>",
		Short: "Delete a VPN user",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			username := args[0]
			deleteUser(configPath, username)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")

	return cmd
}

func exportUserCmd() *cobra.Command {
	var (
		configPath string
		outputPath string
	)

	cmd := &cobra.Command{
		Use:   "export <username>",
		Short: "Export user credentials to CTRU file",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			username := args[0]
			exportUser(configPath, username, outputPath)
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "/etc/torrentvpn/config.yaml", "Path to configuration file")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output path for CTRU file")

	return cmd
}

func createUser(configPath, username string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	userManager := auth.NewUserManager(cfg)

	// Get password from user
	password, err := auth.PromptPassword("Enter password for new user: ")
	if err != nil {
		log.Fatalf("Failed to read password: %v", err)
	}

	user, err := userManager.CreateUser(username, password)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("✓ User '%s' created successfully\n", username)
	fmt.Printf("  User ID: %s\n", user.ID)
	fmt.Printf("  Certificate: %s\n", user.CertPath)
}

func listUsers(configPath string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	userManager := auth.NewUserManager(cfg)
	users, err := userManager.ListUsers()
	if err != nil {
		log.Fatalf("Failed to list users: %v", err)
	}

	if len(users) == 0 {
		fmt.Println("No users found")
		return
	}

	fmt.Println("VPN Users:")
	for _, user := range users {
		fmt.Printf("  • %s (ID: %s, Created: %s)\n", user.Username, user.ID, user.CreatedAt.Format("2006-01-02"))
	}
}

func deleteUser(configPath, username string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	userManager := auth.NewUserManager(cfg)

	if err := userManager.DeleteUser(username); err != nil {
		log.Fatalf("Failed to delete user: %v", err)
	}

	fmt.Printf("✓ User '%s' deleted successfully\n", username)
}

func exportUser(configPath, username, outputPath string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	userManager := auth.NewUserManager(cfg)

	// Get password for encryption
	password, err := auth.PromptPassword("Enter password to encrypt CTRU file: ")
	if err != nil {
		log.Fatalf("Failed to read password: %v", err)
	}

	if outputPath == "" {
		outputPath = fmt.Sprintf("%s.ctru", username)
	}

	if err := userManager.ExportUser(username, password, outputPath); err != nil {
		log.Fatalf("Failed to export user: %v", err)
	}

	fmt.Printf("✓ User credentials exported to: %s\n", outputPath)
	fmt.Println("\nThis file contains:")
	fmt.Println("  • User credentials")
	fmt.Println("  • Server connection details")
	fmt.Println("  • Encryption certificates")
	fmt.Println("\nKeep this file secure!")
}
