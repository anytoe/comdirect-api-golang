# comdirect API Go Client

Go wrapper library for the comdirect API.

## Installation

```bash
go get github.com/anytoe/comdirect-api-golang
```

## Usage

```go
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
    client := comdirect.NewClient(&comdirect.Config{
        TokenStore: comdirect.NewFileTokenStore(""),
    })

    ctx := context.Background()

    if err := client.Authenticate(ctx, comdirect.AuthConfig{
        ClientID:     os.Getenv("COMDIRECT_CLIENT_ID"),
        ClientSecret: os.Getenv("COMDIRECT_CLIENT_SECRET"),
        Username:     os.Getenv("COMDIRECT_USERNAME"),
        Password:     os.Getenv("COMDIRECT_PASSWORD"),
    }, func(challenge string) (string, error) {
        fmt.Println(challenge)
        reader := bufio.NewReader(os.Stdin)
        tan, _ := reader.ReadString('\n')
        return strings.TrimSpace(tan), nil
    }); err != nil {
        log.Fatal(err)
    }

    accounts, err := client.ListAccounts(ctx)
    if err != nil {
        log.Fatal(err)
    }

    for _, a := range accounts {
        fmt.Printf("%s (%s): %.2f %s\n", a.DisplayID, a.IBAN, a.Balance.Value, a.Balance.Currency)
    }
}
```

See `examples/` for runnable examples covering all features.

## Authentication Flow

The `Authenticate` call performs a 5-step OAuth2 flow required by comdirect:

1. **Password grant** — exchanges credentials for an initial token
2. **Get session** — retrieves the session ID
3. **Validate session** — triggers a TAN challenge (photoTAN / pushTAN)
4. **Submit TAN** — confirms the challenge
5. **Secondary grant** — exchanges the validated token for a final access token

The `TANCallback` function is called at step 3 to prompt the user.

## Environment Variables

```
COMDIRECT_CLIENT_ID
COMDIRECT_CLIENT_SECRET
COMDIRECT_USERNAME
COMDIRECT_PASSWORD
```

API credentials can be obtained from the [comdirect developer portal](https://www.comdirect.de/cms/kontakt-zugaenge-api.html).

## Token Storage

The library provides two `TokenStore` implementations:

- **`InMemoryTokenStore`** — default if none is provided. Token is lost when the process exits.
- **`FileTokenStore`** — persists the token to disk (`~/.comdirect/token.json` by default). Survives restarts.

```go
// Explicit file store
client := comdirect.NewClient(&comdirect.Config{
    TokenStore: comdirect.NewFileTokenStore(""),
})

// Implicit in-memory store (default)
client := comdirect.NewClient(&comdirect.Config{})
```

When a token expires, API calls return an error — re-authentication must be triggered manually by calling `Authenticate` again.

> **Note:** The API returns a refresh token which is stored but not yet used. Token refresh without TAN is not yet implemented.

## Contributing

This project is primarily built for personal use, but contributions are welcome. Feel free to open issues or pull requests.

## API Coverage

### Banking
| Method | Description |
|--------|-------------|
| `ListAccounts(ctx)` | All accounts with balances |
| `GetAccountBalance(ctx, accountID)` | Balance for a specific account |
| `ListAccountTransactions(ctx, accountID, filter)` | Transactions with optional direction/state filter |

### Reports
| Method | Description |
|--------|-------------|
| `GetAllBalances(ctx)` | Balances for all products (accounts, cards, depots, loans, savings) |

### Documents
| Method | Description |
|--------|-------------|
| `ListDocuments(ctx, filter)` | Paginated list of mailbox documents |
