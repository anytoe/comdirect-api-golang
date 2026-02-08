package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/anytoe/comdirect-api-golang/pkg/comdirect"
)

func main() {
	// Create client configuration
	// Token path can be overridden via COMDIRECT_TOKEN_FILE (default: ~/.comdirect/token.json)
	tokenStore := comdirect.NewFileTokenStore(os.Getenv("COMDIRECT_TOKEN_FILE"))
	config := &comdirect.Config{
		Host:       "api.comdirect.de",
		TokenStore: tokenStore,
	}

	// Create new client
	client := comdirect.NewClient(config)

	// Read credentials from environment variables
	authConfig := comdirect.AuthConfig{
		ClientID:     os.Getenv("COMDIRECT_CLIENT_ID"),
		ClientSecret: os.Getenv("COMDIRECT_CLIENT_SECRET"),
		Username:     os.Getenv("COMDIRECT_USERNAME"),
		Password:     os.Getenv("COMDIRECT_PASSWORD"),
	}

	// Validate credentials are set
	if authConfig.ClientID == "" || authConfig.ClientSecret == "" || authConfig.Username == "" || authConfig.Password == "" {
		log.Fatal("Error: Required environment variables not set")
	}

	fmt.Println("=== Debug Mode ===")
	fmt.Printf("Host: %s\n", config.Host)
	fmt.Printf("Client ID: %s\n", authConfig.ClientID)
	fmt.Printf("Username: %s\n", authConfig.Username)
	fmt.Println()

	ctx := context.Background()

	// Reuse cached token if still valid, otherwise authenticate
	if tokenStore.IsValid() {
		fmt.Println("Using cached token...")
	} else {
		// TAN callback - read from stdin
		tanCallback := func(challenge string) (string, error) {
			fmt.Printf("\n=== TAN Required ===\n%s\n", challenge)
			fmt.Print("Hit ENTER when ready: ")
			reader := bufio.NewReader(os.Stdin)
			tan, err := reader.ReadString('\n')
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(tan), nil
		}

		fmt.Println("Starting authentication...")
		if err := client.Authenticate(ctx, authConfig, tanCallback); err != nil {
			fmt.Printf("\n=== Authentication Failed ===\n")
			fmt.Printf("Error: %v\n", err)
			fmt.Println()
			fmt.Println("Troubleshooting tips:")
			fmt.Println("1. Verify your credentials are correct")
			fmt.Println("2. Check if your account is locked")
			fmt.Println("3. Ensure you have API access enabled")
			fmt.Println("4. Try running with HTTPS_PROXY if behind a proxy")
			os.Exit(1)
		}
		fmt.Println("Authentication successful!")
	}

	// Test API call
	fmt.Println("Fetching accounts...")
	accounts, err := client.ListAccounts(ctx)
	if err != nil {
		log.Printf("Failed to list accounts: %v", err)
		os.Exit(1)
	}

	fmt.Printf("\nFound %d accounts:\n", len(accounts))
	for _, account := range accounts {
		fmt.Printf("  - %s (%s): %s %.2f %s\n",
			account.DisplayID,
			account.IBAN,
			account.AccountType,
			account.Balance.Value,
			account.Balance.Currency,
		)
	}
}
