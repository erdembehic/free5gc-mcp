// Package sbi is a minimal HTTP client for free5gc NF service-based interfaces.
package sbi

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	maxBodyBytes   = 10 << 20
	defaultTimeout = 15 * time.Second
)

// ErrNotConfigured is returned by NewFromEnv when <NF>_BASE_URL is not set.
var ErrNotConfigured = errors.New("base URL is not set")

// NF identifies a network function. Name is the 3GPP NF type (AMF, SMF, ...) and the
// prefix of its environment variables.
type NF struct {
	Name string
	// ScopeOverrides maps the first path segment to the OAuth2 scope the NF checks when it
	// differs from the segment itself; an empty scope means the resource needs no token.
	ScopeOverrides map[string]string
}

// APIError describes a failed SBI call. StatusCode is 0 when no HTTP response was received.
type APIError struct {
	NF         string
	StatusCode int
	Detail     string
	Endpoint   string
	Method     string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s API %s %s -> %d: %s", e.NF, e.Method, e.Endpoint, e.StatusCode, e.Detail)
}

// Client calls the SBI REST API of one NF.
type Client struct {
	nf      NF
	baseURL string
	token   string
	oauth   *tokenSource
	http    *http.Client
}

// NewFromEnv builds a Client from the <NF>_* environment variables.
func NewFromEnv(nf NF) (*Client, error) {
	prefix := nf.Name
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv(prefix+"_BASE_URL")), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("%s_BASE_URL: %w", prefix, ErrNotConfigured)
	}
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%s_BASE_URL must be an absolute http(s) URL, got %q", prefix, baseURL)
	}

	timeout, err := secondsEnv(prefix+"_TIMEOUT", defaultTimeout)
	if err != nil {
		return nil, err
	}
	verifySSL, err := boolEnv(prefix+"_VERIFY_SSL", true)
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{Timeout: timeout, Transport: newTransport(verifySSL)}
	oauth, err := newTokenSourceFromEnv(nf.Name, httpClient)
	if err != nil {
		return nil, err
	}

	return &Client{
		nf:      nf,
		baseURL: baseURL,
		token:   strings.TrimSpace(os.Getenv(prefix + "_TOKEN")),
		oauth:   oauth,
		http:    httpClient,
	}, nil
}

// Get performs a GET request. params may be nil.
func (c *Client) Get(ctx context.Context, path string, params url.Values) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, path, params, nil)
}

// Post performs a POST request with body encoded as JSON.
func (c *Client) Post(ctx context.Context, path string, body any) (json.RawMessage, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, c.apiError(0, "marshal request body: "+err.Error(), path, http.MethodPost)
	}
	return c.do(ctx, http.MethodPost, path, nil, b)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

func (c *Client) apiError(status int, detail, path, method string) *APIError {
	return &APIError{NF: c.nf.Name, StatusCode: status, Detail: detail, Endpoint: path, Method: method}
}

func (c *Client) do(
	ctx context.Context, method, path string, params url.Values, body []byte,
) (json.RawMessage, error) {
	if err := validatePath(path); err != nil {
		return nil, c.apiError(0, err.Error(), path, method)
	}
	req, err := c.newRequest(ctx, method, path, params, body)
	if err != nil {
		return nil, c.apiError(0, err.Error(), path, method)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, c.apiError(0, "connection error: "+err.Error(), path, method)
	}
	defer closeBody(resp.Body)

	raw, err := readBody(resp.Body)
	if err != nil {
		return nil, c.apiError(resp.StatusCode, err.Error(), path, method)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, c.apiError(resp.StatusCode, extractDetail(raw), path, method)
	}
	if len(raw) == 0 {
		return json.RawMessage("{}"), nil
	}
	return raw, nil
}

func (c *Client) newRequest(
	ctx context.Context, method, path string, params url.Values, body []byte,
) (*http.Request, error) {
	u := c.baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	auth, err := c.authorization(ctx, path)
	if err != nil {
		return nil, err
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	return req, nil
}

func (c *Client) authorization(ctx context.Context, path string) (string, error) {
	if c.oauth != nil {
		scope := serviceName(path)
		if override, ok := c.nf.ScopeOverrides[scope]; ok {
			scope = override
		}
		if scope == "" {
			return "", nil
		}
		token, err := c.oauth.Token(ctx, scope)
		if err != nil {
			return "", err
		}
		return "Bearer " + token, nil
	}
	if c.token != "" {
		return "Bearer " + c.token, nil
	}
	return "", nil
}

// validatePath rejects dot segments, empty interior segments and query/fragment
// characters so a tool argument cannot redirect the call to another SBI resource.
func validatePath(p string) error {
	if !strings.HasPrefix(p, "/") {
		return errors.New("path must start with /")
	}
	if strings.ContainsAny(p, "?#") {
		return errors.New("path must not contain ? or #")
	}
	segments := strings.Split(p[1:], "/")
	for i, seg := range segments {
		decoded, err := url.PathUnescape(seg)
		if err != nil {
			return fmt.Errorf("invalid path segment %q", seg)
		}
		if decoded == "." || decoded == ".." {
			return fmt.Errorf("path segment %q is not allowed", seg)
		}
		if seg == "" && i != len(segments)-1 {
			return errors.New("path contains an empty segment (missing identifier?)")
		}
	}
	return nil
}

// serviceName returns the SBI service name (OAuth2 scope) of a request path,
// e.g. "/namf-comm/v1/ue-contexts/x" -> "namf-comm".
func serviceName(path string) string {
	name, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	return name
}

func readBody(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if len(raw) > maxBodyBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxBodyBytes)
	}
	return raw, nil
}

func closeBody(body io.Closer) {
	if err := body.Close(); err != nil {
		slog.Debug("close response body", "error", err)
	}
}

// extractDetail pulls a human-readable message from a ProblemDetails (or similar) error body.
func extractDetail(raw []byte) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err == nil {
		for _, k := range []string{"cause", "detail", "message", "title", "error"} {
			if v, ok := m[k]; ok {
				return fmt.Sprintf("%v", v)
			}
		}
	}
	if len(raw) > 200 {
		return string(raw[:200])
	}
	return string(raw)
}

func newTransport(verifySSL bool) http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	if !verifySSL {
		t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // explicit opt-in via _VERIFY_SSL=false
	}
	return t
}

func boolEnv(key string, def bool) (bool, error) {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "":
		return def, nil
	case "no":
		return false, nil
	case "yes":
		return true, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: invalid boolean %q", key, v)
	}
	return b, nil
}

func secondsEnv(key string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	secs, err := strconv.ParseFloat(v, 64)
	if err != nil || secs <= 0 {
		return 0, fmt.Errorf("%s: expected a positive number of seconds, got %q", key, v)
	}
	return time.Duration(secs * float64(time.Second)), nil
}
