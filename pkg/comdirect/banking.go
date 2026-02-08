package comdirect

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/anytoe/comdirect-api-golang/internal/debug"
	"github.com/anytoe/comdirect-api-golang/internal/generated/models"
	"github.com/go-openapi/strfmt"
	"github.com/google/uuid"
)

type bankingRepository struct {
	host       string
	httpClient *http.Client
	tokenStore TokenStore
	sessionID  string
}

func newBankingRepository(host string, tokenStore TokenStore) *bankingRepository {
	return &bankingRepository{
		host:       host,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		tokenStore: tokenStore,
		sessionID:  uuid.New().String(),
	}
}

func (r *bankingRepository) addHeaders(req *http.Request, accessToken string) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	requestInfo := fmt.Sprintf(`{"clientRequestId":{"sessionId":"%s","requestId":"%d"}}`,
		r.sessionID, time.Now().UnixNano()/1e6)
	req.Header.Set("x-http-request-info", requestInfo)
}

func (r *bankingRepository) loadToken() (string, error) {
	token, err := r.tokenStore.LoadToken()
	if err != nil {
		return "", fmt.Errorf("failed to load token: %w", err)
	}
	return token.AccessToken, nil
}

func (r *bankingRepository) doGet(ctx context.Context, url string) ([]byte, error) {
	accessToken, err := r.loadToken()
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	r.addHeaders(req, accessToken)

	debug.Log("GET %s", url)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	debug.Log("Response Status: %d", resp.StatusCode)
	debug.Log("Response Body:\n%s", string(body))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (r *bankingRepository) getAccountBalances(ctx context.Context) ([]*models.AccountBalance, error) {
	url := fmt.Sprintf("https://%s/api/banking/clients/user/v2/accounts/balances", r.host)

	body, err := r.doGet(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("get account balances failed: %w", err)
	}

	var result struct {
		Values []map[string]interface{} `json:"values"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	debug.Log("Found %d account(s) in response", len(result.Values))

	balances := make([]*models.AccountBalance, 0, len(result.Values))
	for i, item := range result.Values {
		balances = append(balances, parseAccountBalance(item))
		debug.Log("Successfully parsed account %d", i)
	}

	return balances, nil
}

func (r *bankingRepository) getAccountBalance(ctx context.Context, accountID string) (*models.AccountBalance, error) {
	url := fmt.Sprintf("https://%s/api/banking/v2/accounts/%s/balances", r.host, accountID)

	body, err := r.doGet(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("get account balance failed: %w", err)
	}

	var item map[string]interface{}
	if err := json.Unmarshal(body, &item); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return parseAccountBalance(item), nil
}

func (r *bankingRepository) getAccountTransactions(ctx context.Context, accountID string, filter TransactionFilter) ([]*models.AccountTransaction, error) {
	url := fmt.Sprintf("https://%s/api/banking/v1/accounts/%s/transactions", r.host, accountID)

	// Append optional query params
	params := ""
	if filter.Direction != "" {
		params += fmt.Sprintf("transactionDirection=%s&", filter.Direction)
	}
	if filter.State != "" {
		params += fmt.Sprintf("transactionState=%s&", filter.State)
	}
	if params != "" {
		url += "?" + params[:len(params)-1] // trim trailing &
	}

	body, err := r.doGet(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("get account transactions failed: %w", err)
	}

	var result struct {
		Values []map[string]interface{} `json:"values"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	debug.Log("Found %d transaction(s) in response", len(result.Values))

	transactions := make([]*models.AccountTransaction, 0, len(result.Values))
	for _, item := range result.Values {
		transactions = append(transactions, parseAccountTransaction(item))
	}

	return transactions, nil
}

// parseAccountBalance converts a raw JSON map to an AccountBalance model
func parseAccountBalance(item map[string]interface{}) *models.AccountBalance {
	ab := &models.AccountBalance{}

	if accountID, ok := item["accountId"].(string); ok {
		ab.AccountID = accountID
	}

	if accountData, ok := item["account"].(map[string]interface{}); ok {
		ab.Account = &models.Account{}
		if val, ok := accountData["accountId"].(string); ok {
			ab.Account.AccountID = val
		}
		if val, ok := accountData["accountDisplayId"].(string); ok {
			ab.Account.AccountDisplayID = val
		}
		if val, ok := accountData["iban"].(string); ok {
			ab.Account.Iban = val
		}
		if val, ok := accountData["currency"].(string); ok {
			ab.Account.Currency = &models.CurrencyString{Currency: val}
		}
		if typeData, ok := accountData["accountType"].(map[string]interface{}); ok {
			ab.Account.AccountType = &models.EnumText{}
			if key, ok := typeData["key"].(string); ok {
				ab.Account.AccountType.Key = key
			}
			if text, ok := typeData["text"].(string); ok {
				ab.Account.AccountType.Text = text
			}
		}
	}

	if balanceData, ok := item["balance"].(map[string]interface{}); ok {
		ab.Balance = &models.AmountValue{}
		if val, ok := balanceData["value"].(string); ok {
			ab.Balance.Value = val
		}
		if val, ok := balanceData["unit"].(string); ok {
			ab.Balance.Unit = val
		}
	}

	if cashData, ok := item["availableCashAmount"].(map[string]interface{}); ok {
		ab.AvailableCashAmount = &models.AmountValue{}
		if val, ok := cashData["value"].(string); ok {
			ab.AvailableCashAmount.Value = val
		}
		if val, ok := cashData["unit"].(string); ok {
			ab.AvailableCashAmount.Unit = val
		}
	}

	return ab
}

// parseAccountTransaction converts a raw JSON map to an AccountTransaction model
func parseAccountTransaction(item map[string]interface{}) *models.AccountTransaction {
	t := &models.AccountTransaction{}

	if val, ok := item["reference"].(string); ok {
		t.Reference = val
	}
	if val, ok := item["bookingStatus"].(string); ok {
		t.BookingStatus = val
	}
	if val, ok := item["remittanceInfo"].(string); ok {
		t.RemittanceInfo = val
	}
	if val, ok := item["valutaDate"].(string); ok {
		t.ValutaDate = val
	}
	if val, ok := item["bookingDate"].(string); ok {
		if d, err := time.Parse("2006-01-02", val); err == nil {
			t.BookingDate = &models.DateString{Date: strfmt.Date(d)}
		}
	}
	if amountData, ok := item["amount"].(map[string]interface{}); ok {
		t.Amount = &models.AmountValue{}
		if val, ok := amountData["value"].(string); ok {
			t.Amount.Value = val
		}
		if val, ok := amountData["unit"].(string); ok {
			t.Amount.Unit = val
		}
	}
	if typeData, ok := item["transactionType"].(map[string]interface{}); ok {
		t.TransactionType = &models.EnumText{}
		if key, ok := typeData["key"].(string); ok {
			t.TransactionType.Key = key
		}
		if text, ok := typeData["text"].(string); ok {
			t.TransactionType.Text = text
		}
	}

	t.Creditor = parseAccountInfo(item["creditor"])
	t.Deptor = parseAccountInfo(item["deptor"])
	t.Remitter = parseAccountInfo(item["remitter"])

	return t
}

func parseAccountInfo(raw interface{}) *models.AccountInformation {
	data, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	info := &models.AccountInformation{}
	if val, ok := data["holderName"].(string); ok {
		info.HolderName = val
	}
	if val, ok := data["iban"].(string); ok {
		info.Iban = val
	}
	if val, ok := data["bic"].(string); ok {
		info.Bic = val
	}
	return info
}
