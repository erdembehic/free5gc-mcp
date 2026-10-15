package sbi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var testNF = NF{Name: "TST", ScopeOverrides: map[string]string{"alias": "nsvc-real", "open": ""}}

const testInstanceID = "6b1c2c1e-1111-4222-8333-444455556666"

func writeBody(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if _, err := w.Write([]byte(body)); err != nil {
		t.Error(err)
	}
}

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	t.Setenv("TST_BASE_URL", srv.URL+"/")
	c, err := NewFromEnv(testNF)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewFromEnv(t *testing.T) {
	t.Setenv("TST_BASE_URL", "")
	if _, err := NewFromEnv(testNF); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("unset base URL: got %v, want ErrNotConfigured", err)
	}

	for _, bad := range []string{"not a url", "ftp://host", "http://"} {
		t.Setenv("TST_BASE_URL", bad)
		if _, err := NewFromEnv(testNF); err == nil || errors.Is(err, ErrNotConfigured) {
			t.Errorf("base URL %q: expected a configuration error, got %v", bad, err)
		}
	}

	t.Setenv("TST_BASE_URL", "http://nf.example:8000")
	t.Setenv("TST_TIMEOUT", "abc")
	if _, err := NewFromEnv(testNF); err == nil {
		t.Error("invalid timeout must be rejected")
	}
	t.Setenv("TST_TIMEOUT", "2.5")
	t.Setenv("TST_VERIFY_SSL", "maybe")
	if _, err := NewFromEnv(testNF); err == nil {
		t.Error("invalid VERIFY_SSL must be rejected")
	}
	t.Setenv("TST_VERIFY_SSL", "false")
	if _, err := NewFromEnv(testNF); err != nil {
		t.Errorf("valid configuration rejected: %v", err)
	}
}

func TestGetSendsQueryAndStaticToken(t *testing.T) {
	t.Setenv("TST_TOKEN", "static-token")
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/nsvc/v1/items/a b" || r.URL.Query().Get("k") != "v&w" {
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.EscapedPath(), r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer static-token" {
			t.Errorf("Authorization = %q", got)
		}
		writeBody(t, w, `{"ok":true}`)
	})
	raw, err := c.Get(context.Background(), "/nsvc/v1/items/"+url.PathEscape("a b"), url.Values{"k": {"v&w"}})
	if err != nil || string(raw) != `{"ok":true}` {
		t.Fatalf("Get = %s, %v", raw, err)
	}
}

func TestPostSendsJSONAndEmptyBodyBecomesObject(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusNoContent)
	})
	raw, err := c.Post(context.Background(), "/nsvc/v1/x/release", map[string]any{"cause": "X"})
	if err != nil || string(raw) != "{}" {
		t.Fatalf("Post = %s, %v", raw, err)
	}
}

func TestErrorResponsesBecomeAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		writeBody(t, w, `{"status":404,"cause":"CONTEXT_NOT_FOUND"}`)
	})
	_, err := c.Delete(context.Background(), "/nsvc/v1/x")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.NF != "TST" || apiErr.StatusCode != http.StatusNotFound ||
		apiErr.Detail != "CONTEXT_NOT_FOUND" || apiErr.Method != http.MethodDelete || apiErr.Endpoint != "/nsvc/v1/x" {
		t.Fatalf("unexpected error %#v", err)
	}
}

func TestRejectsPathsThatEscapeTheResource(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(http.ResponseWriter, *http.Request) { calls.Add(1) })
	for _, p := range []string{
		"/nsvc/v1/items/..", "/nsvc/v1/items/%2e%2E/x", "/nsvc/v1/items/./x", "/nsvc/v1/items//x",
		"/nsvc/v1/items?x=1", "/nsvc/v1/items#f", "nsvc/v1",
	} {
		if _, err := c.Get(context.Background(), p, nil); err == nil {
			t.Errorf("path %q was accepted", p)
		}
	}
	if calls.Load() != 0 {
		t.Errorf("%d rejected requests reached the server", calls.Load())
	}
	if err := validatePath("/nsvc/v1/user-plane-info/"); err != nil {
		t.Errorf("trailing slash must be allowed: %v", err)
	}
}

func TestResponseBodyIsLimited(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeBody(t, w, strings.Repeat("a", maxBodyBytes+1))
	})
	if _, err := c.Get(context.Background(), "/nsvc/v1/big", nil); err == nil {
		t.Fatal("oversized body must be rejected")
	}
}

func newFakeNRF(t *testing.T, scopes *[]string) *httptest.Server {
	t.Helper()
	nrf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2/token" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected token request %s %s", r.URL.Path, r.Header.Get("Content-Type"))
		}
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		want := map[string]string{
			"grant_type": "client_credentials", "nfInstanceId": testInstanceID, "nfType": "AF", "targetNfType": "TST",
		}
		for k, v := range want {
			if got := r.PostForm.Get(k); got != v {
				t.Errorf("form %s = %q, want %q", k, got, v)
			}
		}
		*scopes = append(*scopes, r.PostForm.Get("scope"))
		writeBody(t, w, `{"access_token":"tok-`+r.PostForm.Get("scope")+`","token_type":"Bearer","expires_in":1000}`)
	}))
	t.Cleanup(nrf.Close)
	return nrf
}

func TestOAuthTokenPerServiceIsCached(t *testing.T) {
	var scopes []string
	nrf := newFakeNRF(t, &scopes)
	t.Setenv("OAUTH_ENABLED", "true")
	t.Setenv("OAUTH_NRF_URL", nrf.URL)
	t.Setenv("OAUTH_NF_INSTANCE_ID", testInstanceID)
	t.Setenv("TST_TOKEN", "ignored-when-oauth-is-on")

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		scope := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")[0]
		if got := r.Header.Get("Authorization"); got != "Bearer tok-"+scope {
			t.Errorf("%s: Authorization = %q", r.URL.Path, got)
		}
		writeBody(t, w, `{}`)
	})
	for _, p := range []string{"/nsvc-a/v1/x", "/nsvc-a/v1/y", "/nsvc-b/v1/x"} {
		if _, err := c.Get(context.Background(), p, nil); err != nil {
			t.Fatalf("Get %s: %v", p, err)
		}
	}
	if strings.Join(scopes, ",") != "nsvc-a,nsvc-b" {
		t.Errorf("token requests for scopes %v, want one per service", scopes)
	}
}

func TestOAuthScopeOverrides(t *testing.T) {
	var scopes []string
	nrf := newFakeNRF(t, &scopes)
	t.Setenv("TST_OAUTH_ENABLED", "true")
	t.Setenv("TST_OAUTH_NRF_URL", nrf.URL)
	t.Setenv("TST_OAUTH_NF_INSTANCE_ID", testInstanceID)

	var auth string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		writeBody(t, w, `{}`)
	})
	if _, err := c.Get(context.Background(), "/alias/v1/x", nil); err != nil {
		t.Fatal(err)
	}
	if strings.Join(scopes, ",") != "nsvc-real" || auth != "Bearer tok-nsvc-real" {
		t.Errorf("override: scopes %v auth %q", scopes, auth)
	}
	if _, err := c.Get(context.Background(), "/open/v1/x", nil); err != nil {
		t.Fatal(err)
	}
	if len(scopes) != 1 || auth != "" {
		t.Errorf("empty override must skip the token: scopes %v auth %q", scopes, auth)
	}
}

func TestOAuthErrorsAreReported(t *testing.T) {
	nrf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		writeBody(t, w, `{"error":"invalid_scope"}`)
	}))
	t.Cleanup(nrf.Close)
	t.Setenv("TST_OAUTH_ENABLED", "true")
	t.Setenv("NRF_BASE_URL", nrf.URL)
	t.Setenv("TST_OAUTH_NF_INSTANCE_ID", testInstanceID)

	var calls atomic.Int32
	c := newTestClient(t, func(http.ResponseWriter, *http.Request) { calls.Add(1) })
	_, err := c.Get(context.Background(), "/nsvc/v1/x", nil)
	if err == nil || !strings.Contains(err.Error(), "invalid_scope") {
		t.Fatalf("expected the NRF error to surface, got %v", err)
	}
	if calls.Load() != 0 {
		t.Error("SBI must not be called without a token")
	}
}

func TestOAuthRequiresInstanceID(t *testing.T) {
	t.Setenv("TST_BASE_URL", "http://nf.example")
	t.Setenv("OAUTH_ENABLED", "true")
	t.Setenv("OAUTH_NRF_URL", "http://nrf.example")
	t.Setenv("OAUTH_NF_INSTANCE_ID", "")
	if _, err := NewFromEnv(testNF); err == nil {
		t.Fatal("OAuth without nfInstanceId must be rejected")
	}
}

func TestSlowTokenRequestDoesNotBlockOtherScopes(t *testing.T) {
	release := make(chan struct{})
	nrf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if r.PostForm.Get("scope") == "slow" {
			<-release
		}
		writeBody(t, w, `{"access_token":"tok","expires_in":1000}`)
	}))
	t.Cleanup(nrf.Close)
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	ts := &tokenSource{tokenURL: nrf.URL, http: nrf.Client(), cache: map[string]*scopeToken{}}

	slowDone := make(chan struct{})
	go func() {
		defer close(slowDone)
		if _, err := ts.Token(context.Background(), "slow"); err != nil {
			t.Errorf("slow scope: %v", err)
		}
	}()
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
		<-slowDone
	})
	time.Sleep(50 * time.Millisecond)

	done := make(chan error, 1)
	go func() { _, err := ts.Token(context.Background(), "fast"); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("token request for another scope was blocked")
	}
	close(release)
}
