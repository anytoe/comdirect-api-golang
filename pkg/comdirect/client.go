package comdirect

import (
	"context"
	"time"
)

// Client is the main entry point for interacting with the comdirect API
type Client struct {
	auth     *authService
	banking  *bankingRepository
	messages *messagesRepository
	reports  *reportsRepository
	config   *Config
}

// NewClient creates a new comdirect API client
func NewClient(config *Config) *Client {
	if config.Host == "" {
		config.Host = "api.comdirect.de"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.TokenStore == nil {
		config.TokenStore = &InMemoryTokenStore{}
	}

	return &Client{
		auth:     newAuthService(config.Host, config.TokenStore),
		banking:  newBankingRepository(config.Host, config.TokenStore),
		messages: newMessagesRepository(config.Host, config.TokenStore),
		reports:  newReportsRepository(config.Host, config.TokenStore),
		config:   config,
	}
}

// Authenticate performs OAuth2 authentication
func (c *Client) Authenticate(ctx context.Context, authConfig AuthConfig, tanCallback TANCallback) error {
	return c.auth.authenticate(ctx, authConfig, tanCallback)
}

// ListAccounts retrieves all accounts for the authenticated user
func (c *Client) ListAccounts(ctx context.Context) ([]*Account, error) {
	balances, err := c.banking.getAccountBalances(ctx)
	if err != nil {
		return nil, err
	}
	return mapAccountBalances(balances), nil
}

// GetAccountBalance retrieves the balance for a specific account
func (c *Client) GetAccountBalance(ctx context.Context, accountID string) (*Account, error) {
	balance, err := c.banking.getAccountBalance(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return mapAccountBalance(balance), nil
}

// ListAccountTransactions retrieves transactions for a specific account
func (c *Client) ListAccountTransactions(ctx context.Context, accountID string, filter TransactionFilter) ([]*Transaction, error) {
	transactions, err := c.banking.getAccountTransactions(ctx, accountID, filter)
	if err != nil {
		return nil, err
	}
	return mapTransactions(transactions), nil
}

// GetAllBalances retrieves balances for all products (accounts, cards, depots, loans, savings)
func (c *Client) GetAllBalances(ctx context.Context) ([]*ProductBalance, error) {
	items, err := c.reports.getAllBalances(ctx)
	if err != nil {
		return nil, err
	}
	return mapProductBalances(items), nil
}

// DownloadDocument downloads the binary content of a document by its ID.
func (c *Client) DownloadDocument(ctx context.Context, documentID string) ([]byte, error) {
	return c.messages.downloadDocument(ctx, documentID)
}

// ListDocuments retrieves documents from the comdirect mailbox.
// The returned DocumentPage includes the total document count across all pages.
func (c *Client) ListDocuments(ctx context.Context, filter DocumentFilter) (*DocumentPage, error) {
	items, total, err := c.messages.getDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &DocumentPage{Documents: mapDocuments(items), Total: total}, nil
}
