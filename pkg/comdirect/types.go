package comdirect

import "time"

// Account represents a comdirect bank account
type Account struct {
	ID          string
	DisplayID   string
	IBAN        string
	AccountType string
	Currency    string
	Balance     Money
	Available   Money
}

// Money represents a monetary amount
type Money struct {
	Value    float64
	Currency string
}

// Config holds client configuration
type Config struct {
	Host       string
	TokenStore TokenStore
	Timeout    time.Duration
}

// AuthConfig holds OAuth credentials
type AuthConfig struct {
	ClientID     string
	ClientSecret string
	Username     string
	Password     string
}

// TANCallback gets TAN from user.
// challenge param contains the challenge data (e.g., for Photo-TAN)
type TANCallback func(challenge string) (tan string, err error)

// Token holds OAuth access token
type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

// Transaction represents a single account transaction
type Transaction struct {
	Reference      string
	BookingDate    string
	ValutaDate     string
	BookingStatus  string
	Amount         Money
	RemittanceInfo string
	TransactionType string
	Creditor       *AccountInfo
	Debtor         *AccountInfo
	Remitter       *AccountInfo
}

// AccountInfo holds name, IBAN and BIC of a transaction party
type AccountInfo struct {
	Name string
	IBAN string
	BIC  string
}

// TransactionFilter holds optional filters for listing transactions
type TransactionFilter struct {
	// Direction filters by CREDIT, DEBIT or CREDIT_AND_DEBIT (default)
	Direction string
	// State filters by BOOKED, NOTBOOKED or BOTH (default)
	State string
}

// ProductBalance represents a balance entry from the all-balances report.
// ProductType is one of: ACCOUNT, CARD, DEPOT, LOAN, SAVINGS.
// Balance holds the primary monetary value for the product (account balance,
// card balance, depot current value, loan balance or savings amount).
type ProductBalance struct {
	ProductID            string
	ProductType          string
	ClientConnectionType string
	Balance              Money
}

// Document represents a document in the comdirect mailbox
type Document struct {
	ID            string
	Name          string
	DateCreated   string
	MimeType      string
	Deletable     bool
	Advertisement bool
	// Metadata
	Archived    bool
	AlreadyRead bool
	DateRead    string
}

// DocumentPage holds a page of documents and the total count across all pages
type DocumentPage struct {
	Documents []*Document
	// Total is the total number of documents across all pages (paging.matches)
	Total int
}

// DocumentFilter holds optional filters for listing documents
type DocumentFilter struct {
	// PagingFirst is the offset index (default 0)
	PagingFirst int
	// PagingCount is the page size (default 20, max 1000)
	PagingCount int
}

// TokenStore handles token persistence
type TokenStore interface {
	SaveToken(token *Token) error
	LoadToken() (*Token, error)
	Clear() error
}
