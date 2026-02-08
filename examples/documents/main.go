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

	fmt.Println("\n--- Documents ---")
	docs, err := client.ListDocuments(ctx, comdirect.DocumentFilter{PagingCount: 20})
	if err != nil {
		log.Fatalf("Failed to list documents: %v", err)
	}

	if len(docs) == 0 {
		fmt.Println("No documents found.")
		return
	}

	for _, doc := range docs {
		status := " "
		if !doc.AlreadyRead {
			status = "*"
		}
		archived := ""
		if doc.Archived {
			archived = " [archived]"
		}
		fmt.Printf("  %s %s  %-12s  %s%s\n",
			status, doc.DateCreated, doc.MimeType, doc.Name, archived)
	}
	fmt.Printf("\n%d document(s) shown (use PagingFirst/PagingCount to page through more)\n", len(docs))
}
