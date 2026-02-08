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
	tokenStore := comdirect.NewFileTokenStore(os.Getenv("COMDIRECT_TOKEN_FILE"))
	config := &comdirect.Config{
		Host:       "api.comdirect.de",
		TokenStore: tokenStore,
	}
	client := comdirect.NewClient(config)

	authConfig := comdirect.AuthConfig{
		ClientID:     os.Getenv("COMDIRECT_CLIENT_ID"),
		ClientSecret: os.Getenv("COMDIRECT_CLIENT_SECRET"),
		Username:     os.Getenv("COMDIRECT_USERNAME"),
		Password:     os.Getenv("COMDIRECT_PASSWORD"),
	}
	if authConfig.ClientID == "" || authConfig.ClientSecret == "" || authConfig.Username == "" || authConfig.Password == "" {
		log.Fatal("Error: Required environment variables not set (COMDIRECT_CLIENT_ID, COMDIRECT_CLIENT_SECRET, COMDIRECT_USERNAME, COMDIRECT_PASSWORD)")
	}

	ctx := context.Background()

	if tokenStore.IsValid() {
		fmt.Println("Using cached token...")
	} else {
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

		fmt.Println("Authenticating...")
		if err := client.Authenticate(ctx, authConfig, tanCallback); err != nil {
			log.Fatalf("Authentication failed: %v", err)
		}
		fmt.Println("Authentication successful!")
	}

	fmt.Println("\n--- All Product Balances ---")
	balances, err := client.GetAllBalances(ctx)
	if err != nil {
		log.Fatalf("Failed to get all balances: %v", err)
	}

	if len(balances) == 0 {
		fmt.Println("No balances found.")
		return
	}

	for _, pb := range balances {
		fmt.Printf("  %-8s  %-20s  %8.2f %s\n",
			pb.ProductType, pb.ProductID, pb.Balance.Value, pb.Balance.Currency)
	}
}
