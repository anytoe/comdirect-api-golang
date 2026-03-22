package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/anytoe/comdirect-api-golang/pkg/comdirect"
)

const stateFileName = ".download_state.json"

type state struct {
	PagingFirst int `json:"paging_first"`
}

func readState(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var s state
	if err := json.Unmarshal(data, &s); err != nil {
		return 0
	}
	return s.PagingFirst
}

func writeState(path string, offset int) error {
	data, err := json.Marshal(state{PagingFirst: offset})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func mimeToExt(mimeType string) string {
	switch mimeType {
	case "application/pdf":
		return ".pdf"
	case "text/html":
		return ".html"
	default:
		return ".bin"
	}
}

func sanitizeName(name string) string {
	r := strings.NewReplacer("/", "-", "\\", "-", ":", "-")
	return r.Replace(name)
}

func docDate(dateCreated string) string {
	if len(dateCreated) >= 10 {
		return dateCreated[:10]
	}
	return dateCreated
}

func main() {
	pageSize := flag.Int("page-size", 100, "Number of documents per page")
	target := flag.String("target", "", "Target folder path (required)")
	useStateFile := flag.Bool("state-file", false, "Enable resume support via a state file in the target folder")
	overwrite := flag.Bool("overwrite", false, "Overwrite files that already exist")
	delay := flag.Duration("delay", 500*time.Millisecond, "Delay between downloads to avoid rate limiting")
	flag.Parse()

	if *target == "" {
		log.Fatal("Error: --target is required")
	}

	if err := os.MkdirAll(*target, 0755); err != nil {
		log.Fatalf("Failed to create target folder: %v", err)
	}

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

	statePath := filepath.Join(*target, stateFileName)
	offset := 0
	if *useStateFile {
		offset = readState(statePath)
		if offset > 0 {
			fmt.Printf("Resuming from offset %d\n", offset)
		}
	}

	downloaded := 0
	skipped := 0
	total := -1

	for {
		page, err := client.ListDocuments(ctx, comdirect.DocumentFilter{
			PagingFirst: offset,
			PagingCount: *pageSize,
		})
		if err != nil {
			log.Fatalf("Failed to list documents: %v", err)
		}

		if total < 0 {
			total = page.Total
			fmt.Printf("Total documents: %d\n\n", total)
		}

		if len(page.Documents) == 0 {
			break
		}

		for _, doc := range page.Documents {
			downloaded++
			ext := mimeToExt(doc.MimeType)
			filename := fmt.Sprintf("%s - %s%s", docDate(doc.DateCreated), sanitizeName(doc.Name), ext)
			destPath := filepath.Join(*target, filename)

			if _, err := os.Stat(destPath); err == nil && !*overwrite {
				fmt.Printf("[%d/%d] Skipping (exists): %s\n", downloaded+skipped, total, filename)
				skipped++
				downloaded--
				continue
			}

			data, err := client.DownloadDocument(ctx, doc.ID)
			if err != nil {
				if strings.Contains(err.Error(), "status 401") || strings.Contains(err.Error(), "status 429") {
					fmt.Printf("\nStopped: %s\n", err)
					fmt.Printf("Progress: %d downloaded, %d skipped.\n", downloaded-1, skipped)
					if werr := writeState(statePath, offset); werr == nil {
						fmt.Printf("Progress saved. Re-run with --state-file to resume from offset %d.\n", offset)
					}
					os.Exit(1)
				}
				log.Fatalf("Failed to download %s: %v", doc.ID, err)
			}

			if err := os.WriteFile(destPath, data, 0644); err != nil {
				log.Fatalf("Failed to write %s: %v", destPath, err)
			}

			fmt.Printf("[%d/%d] Downloaded: %s\n", downloaded+skipped, total, filename)
			time.Sleep(*delay)
		}

		offset += *pageSize

		if *useStateFile {
			if err := writeState(statePath, offset); err != nil {
				log.Printf("Warning: failed to write state file: %v", err)
			}
		}

		if offset >= total {
			break
		}
	}

	if *useStateFile {
		os.Remove(statePath)
	}

	fmt.Printf("\nDone. Downloaded: %d, Skipped: %d\n", downloaded, skipped)
}
