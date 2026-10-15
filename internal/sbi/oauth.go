package sbi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Tokens are refreshed this long before the expiry announced by the NRF.
const tokenExpiryMargin = 30 * time.Second

// tokenSource obtains OAuth2 access tokens from the NRF (Nnrf_AccessToken, TS 29.510)
// and caches one token per SBI service name, which free5gc NFs check against the token scope.
type tokenSource struct {
	tokenURL     string
	nfInstanceID string
	nfType       string
	targetNfType string
	http         *http.Client

	mu    sync.Mutex // guards cache; never held during a token request
	cache map[string]*scopeToken
}

type cachedToken struct {
	value  string
	expiry time.Time
}

// scopeToken serializes token requests per scope so a slow NRF answer for one scope
// does not block calls that use another scope.
type scopeToken struct {
	mu  sync.Mutex
	tok cachedToken
}

// newTokenSourceFromEnv returns nil when OAuth2 is not enabled for the target NF.
func newTokenSourceFromEnv(target string, httpClient *http.Client) (*tokenSource, error) {
	enabled, err := boolEnv(oauthEnvKey(target, "ENABLED"), false)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, nil
	}

	nrfURL := oauthEnv(target, "NRF_URL")
	if nrfURL == "" {
		nrfURL = strings.TrimSpace(os.Getenv("NRF_BASE_URL"))
	}
	if nrfURL == "" {
		return nil, fmt.Errorf("OAuth2 is enabled but no NRF URL is set (%s_OAUTH_NRF_URL, OAUTH_NRF_URL or NRF_BASE_URL)",
			target)
	}
	nfInstanceID := oauthEnv(target, "NF_INSTANCE_ID")
	if nfInstanceID == "" {
		return nil, fmt.Errorf("OAuth2 is enabled but %s_OAUTH_NF_INSTANCE_ID / OAUTH_NF_INSTANCE_ID is not set", target)
	}
	nfType := oauthEnv(target, "NF_TYPE")
	if nfType == "" {
		nfType = "AF"
	}

	return &tokenSource{
		tokenURL:     strings.TrimRight(nrfURL, "/") + "/oauth2/token",
		nfInstanceID: nfInstanceID,
		nfType:       nfType,
		targetNfType: target,
		http:         httpClient,
		cache:        map[string]*scopeToken{},
	}, nil
}

// oauthEnvKey returns the NF-specific variable name when it is set, otherwise the shared one.
func oauthEnvKey(target, key string) string {
	specific := target + "_OAUTH_" + key
	if strings.TrimSpace(os.Getenv(specific)) != "" {
		return specific
	}
	return "OAUTH_" + key
}

func oauthEnv(target, key string) string {
	return strings.TrimSpace(os.Getenv(oauthEnvKey(target, key)))
}

// Token returns a valid access token for the given scope, requesting a new one when needed.
func (t *tokenSource) Token(ctx context.Context, scope string) (string, error) {
	t.mu.Lock()
	entry, ok := t.cache[scope]
	if !ok {
		entry = &scopeToken{}
		t.cache[scope] = entry
	}
	t.mu.Unlock()

	entry.mu.Lock()
	defer entry.mu.Unlock()
	if entry.tok.value != "" && time.Now().Before(entry.tok.expiry) {
		return entry.tok.value, nil
	}
	tok, err := t.fetch(ctx, scope)
	if err != nil {
		return "", err
	}
	entry.tok = tok
	return tok.value, nil
}

func (t *tokenSource) fetch(ctx context.Context, scope string) (cachedToken, error) {
	form := url.Values{
		"grant_type":   {"client_credentials"},
		"nfInstanceId": {t.nfInstanceID},
		"nfType":       {t.nfType},
		"targetNfType": {t.targetNfType},
		"scope":        {scope},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return cachedToken{}, fmt.Errorf("oauth2: build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := t.http.Do(req)
	if err != nil {
		return cachedToken{}, fmt.Errorf("oauth2: token request: %w", err)
	}
	defer closeBody(resp.Body)

	raw, err := readBody(resp.Body)
	if err != nil {
		return cachedToken{}, fmt.Errorf("oauth2: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return cachedToken{}, fmt.Errorf("oauth2: NRF refused token for scope %q: %d %s",
			scope, resp.StatusCode, extractDetail(raw))
	}

	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err = json.Unmarshal(raw, &body); err != nil {
		return cachedToken{}, fmt.Errorf("oauth2: decode token response: %w", err)
	}
	if body.AccessToken == "" {
		return cachedToken{}, errors.New("oauth2: NRF returned an empty access_token")
	}

	ttl := time.Duration(body.ExpiresIn)*time.Second - tokenExpiryMargin
	return cachedToken{value: body.AccessToken, expiry: time.Now().Add(ttl)}, nil
}
