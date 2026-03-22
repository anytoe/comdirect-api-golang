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

type messagesRepository struct {
	host       string
	httpClient *http.Client
	tokenStore TokenStore
	sessionID  string
}

func newMessagesRepository(host string, tokenStore TokenStore) *messagesRepository {
	return &messagesRepository{
		host:       host,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		tokenStore: tokenStore,
		sessionID:  uuid.New().String(),
	}
}

func (r *messagesRepository) addHeaders(req *http.Request, accessToken string) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	requestInfo := fmt.Sprintf(`{"clientRequestId":{"sessionId":"%s","requestId":"%d"}}`,
		r.sessionID, time.Now().UnixNano()/1e6)
	req.Header.Set("x-http-request-info", requestInfo)
}

func (r *messagesRepository) doGet(ctx context.Context, url string) ([]byte, error) {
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

func (r *messagesRepository) downloadDocument(ctx context.Context, documentID string) ([]byte, error) {
	url := fmt.Sprintf("https://%s/api/messages/v2/documents/%s", r.host, documentID)

	token, err := r.tokenStore.LoadToken()
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	r.addHeaders(req, token.AccessToken)
	req.Header.Set("Accept", "application/pdf, text/html")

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

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download document failed with status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (r *messagesRepository) getDocuments(ctx context.Context, filter DocumentFilter) ([]map[string]interface{}, int, error) {
	url := fmt.Sprintf("https://%s/api/messages/clients/user/v2/documents", r.host)

	params := ""
	if filter.PagingFirst > 0 {
		params += fmt.Sprintf("paging-first=%d&", filter.PagingFirst)
	}
	if filter.PagingCount > 0 {
		params += fmt.Sprintf("paging-count=%d&", filter.PagingCount)
	}
	if params != "" {
		url += "?" + params[:len(params)-1]
	}

	body, err := r.doGet(ctx, url)
	if err != nil {
		return nil, 0, fmt.Errorf("get documents failed: %w", err)
	}

	var result struct {
		Paging struct {
			Matches int `json:"matches"`
		} `json:"paging"`
		Values []map[string]interface{} `json:"values"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, 0, fmt.Errorf("failed to parse response: %w", err)
	}

	debug.Log("Found %d document(s) in response (total: %d)", len(result.Values), result.Paging.Matches)
	return result.Values, result.Paging.Matches, nil
}
