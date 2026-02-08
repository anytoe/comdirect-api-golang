package comdirect

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/anytoe/comdirect-api-golang/internal/debug"
	"github.com/google/uuid"
)

type reportsRepository struct {
	host       string
	httpClient *http.Client
	tokenStore TokenStore
	sessionID  string
}

func newReportsRepository(host string, tokenStore TokenStore) *reportsRepository {
	return &reportsRepository{
		host:       host,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		tokenStore: tokenStore,
		sessionID:  uuid.New().String(),
	}
}

func (r *reportsRepository) addHeaders(req *http.Request, accessToken string) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	requestInfo := fmt.Sprintf(`{"clientRequestId":{"sessionId":"%s","requestId":"%d"}}`,
		r.sessionID, time.Now().UnixNano()/1e6)
	req.Header.Set("x-http-request-info", requestInfo)
}

func (r *reportsRepository) doGet(ctx context.Context, url string) ([]byte, error) {
	token, err := r.tokenStore.LoadToken()
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	r.addHeaders(req, token.AccessToken)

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

func (r *reportsRepository) getAllBalances(ctx context.Context) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("https://%s/api/reports/participants/user/v1/allbalances", r.host)

	body, err := r.doGet(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("get all balances failed: %w", err)
	}

	var result struct {
		Values []map[string]interface{} `json:"values"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	debug.Log("Found %d product balance(s) in response", len(result.Values))
	return result.Values, nil
}
