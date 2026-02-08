package comdirect

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anytoe/comdirect-api-golang/internal/debug"
	"github.com/google/uuid"
)

type authService struct {
	host         string
	tokenURL     string
	sessionRepo  *sessionRepository
	tokenStore   TokenStore
	client       *http.Client
	sessionID    string
	initialToken string
}

func newAuthService(host string, tokenStore TokenStore) *authService {
	return &authService{
		host:       host,
		tokenURL:   fmt.Sprintf("https://%s/oauth/token", host),
		tokenStore: tokenStore,
		client:     &http.Client{Timeout: 30 * time.Second},
		sessionID:  uuid.New().String(),
	}
}

// authenticate performs the 5-step OAuth flow
func (s *authService) authenticate(ctx context.Context, config AuthConfig, tanCallback TANCallback) error {
	// Step 1: Password grant
	token1, err := s.passwordGrant(ctx, config)
	if err != nil {
		return fmt.Errorf("step 1 (password grant) failed: %w", err)
	}

	if token1.AccessToken == "" {
		return fmt.Errorf("step 1 (password grant) failed: received empty access token")
	}

	s.initialToken = token1.AccessToken
	s.sessionRepo = newSessionRepository(s.host, token1.AccessToken)

	// Step 2: Get session
	sessionID, err := s.sessionRepo.getSessionID(ctx)
	if err != nil {
		return fmt.Errorf("step 2 (get session) failed: %w", err)
	}

	if sessionID == "" {
		return fmt.Errorf("step 2 (get session) failed: received empty session ID")
	}

	// Step 3: Validate session (get TAN challenge)
	challenge, err := s.sessionRepo.validateSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("step 3 (validate session) failed: %w", err)
	}

	// Step 4: Get TAN from user and submit
	var challengeDisplay string
	if challenge.Type == "P_TAN_PUSH" || challenge.Type == "P_TAN" {
		challengeDisplay = "Please confirm the login request in your comdirect photoTAN app.\nAfter confirming, press Enter to continue"
	} else {
		challengeDisplay = fmt.Sprintf("Challenge ID: %s, Type: %s", challenge.ID, challenge.Type)
	}

	tan, err := tanCallback(challengeDisplay)
	if err != nil {
		return fmt.Errorf("TAN callback failed: %w", err)
	}

	err = s.sessionRepo.patchSession(ctx, sessionID, tan, challenge)
	if err != nil {
		return fmt.Errorf("step 4 (patch session with TAN) failed: %w", err)
	}

	// Step 5: Secondary grant with initial token
	token2, err := s.secondaryGrant(ctx, config.ClientID, config.ClientSecret, s.initialToken)
	if err != nil {
		return fmt.Errorf("step 5 (secondary grant) failed: %w", err)
	}

	return s.tokenStore.SaveToken(token2)
}

func (s *authService) passwordGrant(ctx context.Context, config AuthConfig) (*Token, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", config.ClientID)
	data.Set("client_secret", config.ClientSecret)
	data.Set("username", config.Username)
	data.Set("password", config.Password)

	return s.requestToken(ctx, data)
}

func (s *authService) secondaryGrant(ctx context.Context, clientID, clientSecret, token string) (*Token, error) {
	data := url.Values{}
	data.Set("grant_type", "cd_secondary")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("token", token)

	return s.requestToken(ctx, data)
}

func (s *authService) requestToken(ctx context.Context, data url.Values) (*Token, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", s.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	requestInfo := fmt.Sprintf(`{"clientRequestId":{"sessionId":"%s","requestId":"%d"}}`,
		s.sessionID, time.Now().UnixNano()/1e6)
	req.Header.Set("x-http-request-info", requestInfo)

	debug.Log("POST %s", s.tokenURL)
	debug.Log("grant_type=%s, client_id=%s", data.Get("grant_type"), debug.MaskSecret(data.Get("client_id")))

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	debug.Log("OAuth Response Status: %d", resp.StatusCode)

	if resp.StatusCode == http.StatusOK {
		debug.Log("OAuth Success - token received")
	} else {
		debug.Log("OAuth Error: %s", string(bodyBytes))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OAuth request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	return &Token{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
	}, nil
}
