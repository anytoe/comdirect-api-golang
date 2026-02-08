package comdirect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/anytoe/comdirect-api-golang/internal/debug"
	"github.com/anytoe/comdirect-api-golang/internal/generated/models"
	"github.com/google/uuid"
)

type sessionRepository struct {
	host        string
	bearerToken string
	httpClient  *http.Client
	sessionID   string
}

// challengeInfo holds the TAN challenge information
type challengeInfo struct {
	ID   string `json:"id"`
	Type string `json:"typ"`
}

func newSessionRepository(host, bearerToken string) *sessionRepository {
	return &sessionRepository{
		host:        host,
		bearerToken: bearerToken,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		sessionID:   uuid.New().String(),
	}
}

func (r *sessionRepository) addHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+r.bearerToken)
	requestInfo := fmt.Sprintf(`{"clientRequestId":{"sessionId":"%s","requestId":"%d"}}`,
		r.sessionID, time.Now().UnixNano()/1e6)
	req.Header.Set("x-http-request-info", requestInfo)
}

func (r *sessionRepository) getSessionID(ctx context.Context) (string, error) {
	url := fmt.Sprintf("https://%s/api/session/clients/user/v1/sessions", r.host)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	r.addHeaders(req)

	debug.Log("GET %s", url)
	debug.Log("Authorization: Bearer %s", debug.MaskToken(r.bearerToken))

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	debug.Log("Get Session Response Status: %d", resp.StatusCode)
	debug.Log("Get Session Response Body:\n%s", string(body))

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get session failed with status %d: %s", resp.StatusCode, string(body))
	}

	var sessions []*models.Session
	if err := json.Unmarshal(body, &sessions); err != nil {
		return "", fmt.Errorf("failed to parse session response: %w (body: %s)", err, string(body))
	}

	if len(sessions) == 0 {
		return "", fmt.Errorf("no sessions found in response")
	}

	if sessions[0].Identifier == "" {
		return "", fmt.Errorf("session identifier is empty")
	}

	return sessions[0].Identifier, nil
}

func (r *sessionRepository) validateSession(ctx context.Context, sessionID string) (*challengeInfo, error) {
	url := fmt.Sprintf("https://%s/api/session/clients/user/v1/sessions/%s/validate", r.host, sessionID)

	sessionBody := map[string]interface{}{
		"identifier":       sessionID,
		"sessionTanActive": true,
		"activated2FA":     true,
	}
	bodyJSON, err := json.Marshal(sessionBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	r.addHeaders(req)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	debug.Log("Validate Session Response Status: %d", resp.StatusCode)
	debug.Log("Validate Session Response Body:\n%s", string(respBody))

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("validation failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	challengeHeader := resp.Header.Get("x-once-authentication-info")
	if challengeHeader == "" {
		return nil, fmt.Errorf("missing x-once-authentication-info header")
	}

	var info challengeInfo
	if err := json.Unmarshal([]byte(challengeHeader), &info); err != nil {
		return nil, fmt.Errorf("failed to parse challenge info: %w", err)
	}

	debug.Log("Challenge Type: %s (ID: %s)", info.Type, debug.MaskSecret(info.ID))

	return &info, nil
}

func (r *sessionRepository) patchSession(ctx context.Context, sessionID, tan string, info *challengeInfo) error {
	url := fmt.Sprintf("https://%s/api/session/clients/user/v1/sessions/%s", r.host, sessionID)

	sessionBody := &models.Session{
		Identifier:       sessionID,
		SessionTanActive: boolPtr(true),
		Activated2FA:     boolPtr(true),
	}

	bodyJSON, err := json.Marshal(sessionBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "PATCH", url, bytes.NewReader(bodyJSON))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	r.addHeaders(req)

	challengeJSON, err := json.Marshal(map[string]string{"id": info.ID})
	if err != nil {
		return err
	}

	req.Header.Set("x-once-authentication", tan)
	req.Header.Set("x-once-authentication-info", string(challengeJSON))

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	debug.Log("Patch Session Response Status: %d", resp.StatusCode)
	debug.Log("Patch Session Response Body:\n%s", string(respBody))

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("patch session failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

func boolPtr(b bool) *bool {
	return &b
}
