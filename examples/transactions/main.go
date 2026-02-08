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

	// Step 1: list all accounts
	fmt.Println("\n--- Accounts ---")
	accounts, err := client.ListAccounts(ctx)
	if err != nil {
		log.Fatalf("Failed to list accounts: %v", err)
	}
	for _, a := range accounts {
		fmt.Printf("  %s  %-30s  %s  %8.2f %s\n",
			a.ID, a.IBAN, a.AccountType, a.Balance.Value, a.Balance.Currency)
	}

	// Step 2: pick the first account with a non-zero balance
	var target *comdirect.Account
	for _, a := range accounts {
		if a.Balance.Value != 0 {
			target = a
			break
		}
	}
	if target == nil && len(accounts) > 0 {
		target = accounts[0]
	}
	if target == nil {
		fmt.Println("No accounts found.")
		return
	}

	// Step 3: list transactions for that account
	fmt.Printf("\n--- Transactions for account %s ---\n", target.ID)
	transactions, err := client.ListAccountTransactions(ctx, target.ID, comdirect.TransactionFilter{})
	if err != nil {
		log.Fatalf("Failed to list transactions: %v", err)
	}
	if len(transactions) == 0 {
		fmt.Println("  No transactions found.")
		return
	}
	for _, tx := range transactions {
		creditor := "-"
		if tx.Creditor != nil && tx.Creditor.Name != "" {
			creditor = tx.Creditor.Name
		}
		debtor := "-"
		if tx.Debtor != nil && tx.Debtor.Name != "" {
			debtor = tx.Debtor.Name
		}
		fmt.Printf("  %s  %+9.2f %s  %-20s -> %-20s  %s\n",
			tx.BookingDate, tx.Amount.Value, tx.Amount.Currency,
			debtor, creditor, tx.RemittanceInfo)
	}
}
