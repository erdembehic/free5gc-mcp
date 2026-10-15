package app

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/nf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
)

const testToken = "0123456789abcdef-test"

func TestLoadConfigAuthRules(t *testing.T) {
	cases := []struct {
		token, disabled string
		wantErr         bool
	}{
		{"", "", true},
		{"short", "", true},
		{"", "true", false},
		{testToken, "", false},
		{testToken, "not-a-bool", true},
	}
	for _, tc := range cases {
		t.Setenv("MCP_AUTH_TOKEN", tc.token)
		t.Setenv("MCP_AUTH_DISABLED", tc.disabled)
		if _, err := LoadConfig("test"); (err != nil) != tc.wantErr {
			t.Errorf("token=%q disabled=%q: err=%v, wantErr=%v", tc.token, tc.disabled, err, tc.wantErr)
		}
	}
}

func newToolServer() *server.MCPServer {
	s := server.NewMCPServer("test", "test", server.WithToolCapabilities(false))
	noop := func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("ok"), nil
	}
	s.AddTool(mcp.NewTool("viewer", mcp.WithReadOnlyHintAnnotation(true)), noop)
	s.AddTool(mcp.NewTool("writer", mcp.WithReadOnlyHintAnnotation(false), mcp.WithDestructiveHintAnnotation(true)), noop)
	s.AddTool(mcp.NewTool("unannotated"), noop)
	return s
}

func do(t *testing.T, method, url, auth, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			t.Error(cerr)
		}
	}()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

const listReq = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

func TestMCPEndpointRequiresBearerToken(t *testing.T) {
	cfg := Config{Name: "test", AuthToken: testToken}
	srv := httptest.NewServer(NewHandler(cfg, newToolServer(), map[string]any{"status": "healthy"}))
	t.Cleanup(srv.Close)

	for _, auth := range []string{"", "Bearer wrong-token-0000000", testToken, "Bearer", "Basic " + testToken} {
		if code, _ := do(t, http.MethodPost, srv.URL+"/mcp", auth, listReq); code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status %d, want 401", auth, code)
		}
	}
	code, body := do(t, http.MethodPost, srv.URL+"/mcp", "Bearer "+testToken, listReq)
	if code != http.StatusOK || !strings.Contains(body, `"viewer"`) {
		t.Errorf("valid token: status %d body %s", code, body)
	}
	if lowerCode, _ := do(t, http.MethodPost, srv.URL+"/mcp", "bearer "+testToken, listReq); lowerCode != http.StatusOK {
		t.Errorf("lower-case scheme: status %d, want 200", lowerCode)
	}
	if healthCode, _ := do(t, http.MethodGet, srv.URL+"/health", "", ""); healthCode != http.StatusOK {
		t.Errorf("/health must not require auth, got %d", healthCode)
	}
}

func TestOversizedRequestBodyIsRejected(t *testing.T) {
	cfg := Config{Name: "test", AuthToken: testToken}
	srv := httptest.NewServer(NewHandler(cfg, newToolServer(), map[string]any{"status": "healthy"}))
	t.Cleanup(srv.Close)

	big := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"x":"` + strings.Repeat("a", maxRequestBytes) + `"}}`
	if code, _ := do(t, http.MethodPost, srv.URL+"/mcp", "Bearer "+testToken, big); code < 400 {
		t.Errorf("oversized body: status %d, want an error", code)
	}
}

func TestAuthCanBeDisabled(t *testing.T) {
	srv := httptest.NewServer(NewHandler(Config{Name: "test"}, newToolServer(), nil))
	t.Cleanup(srv.Close)
	if code, _ := do(t, http.MethodPost, srv.URL+"/mcp", "", listReq); code != http.StatusOK {
		t.Errorf("status %d, want 200", code)
	}
}

func TestRemoveWriteTools(t *testing.T) {
	s := newToolServer()
	if removed := RemoveWriteTools(s); strings.Join(removed, ",") != "unannotated,writer" {
		t.Errorf("removed %v, want [unannotated writer]", removed)
	}
	srv := httptest.NewServer(NewHandler(Config{Name: "test"}, s, nil))
	t.Cleanup(srv.Close)

	_, body := do(t, http.MethodPost, srv.URL+"/mcp", "", listReq)
	if !strings.Contains(body, `"viewer"`) || strings.Contains(body, `"writer"`) {
		t.Errorf("tools/list after read-only filter: %s", body)
	}
	call := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"writer","arguments":{}}}`
	if _, body = do(t, http.MethodPost, srv.URL+"/mcp", "", call); !strings.Contains(body, "error") {
		t.Errorf("calling a removed tool must fail: %s", body)
	}
}

func clearNFEnv(t *testing.T) {
	t.Helper()
	for _, m := range nf.All {
		t.Setenv(m.NF.Name+"_BASE_URL", "")
	}
	t.Setenv("OAUTH_ENABLED", "")
}

func toolNames(t *testing.T, s *server.MCPServer) string {
	t.Helper()
	var names []string
	for _, tool := range nftest.ListTools(t, s) {
		names = append(names, tool.Name)
	}
	return strings.Join(names, ",")
}

func TestNeedsAtLeastOneNF(t *testing.T) {
	clearNFEnv(t)
	if _, _, err := NewMCPServer(Config{Name: "t"}, nf.All); err == nil {
		t.Fatal("expected an error when no NF is configured")
	}
}

func TestFailsOnInvalidNFConfig(t *testing.T) {
	clearNFEnv(t)
	t.Setenv("NRF_BASE_URL", "http://nrf.example")
	t.Setenv("AMF_BASE_URL", "ftp://amf.example")
	_, _, err := NewMCPServer(Config{Name: "t"}, nf.All)
	if err == nil || !strings.Contains(err.Error(), "AMF") {
		t.Fatalf("expected an AMF configuration error, got %v", err)
	}
}

func TestRegistersConfiguredNFs(t *testing.T) {
	clearNFEnv(t)
	t.Setenv("AMF_BASE_URL", "http://amf.example")
	t.Setenv("NRF_BASE_URL", "http://nrf.example")

	s, enabled, err := NewMCPServer(Config{Name: "t"}, nf.All)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(enabled, ",") != "AMF,NRF" {
		t.Errorf("enabled = %v, want [AMF NRF]", enabled)
	}
	names := toolNames(t, s)
	if !strings.Contains(names, "amf_ue_list") || !strings.Contains(names, "nrf_nf_instance_deregister") ||
		strings.Contains(names, "smf_") {
		t.Errorf("unexpected tool set: %s", names)
	}

	ro, _, err := NewMCPServer(Config{Name: "t", ReadOnly: true}, nf.All)
	if err != nil {
		t.Fatal(err)
	}
	roNames := toolNames(t, ro)
	if strings.Contains(roNames, "nrf_nf_instance_deregister") || strings.Contains(roNames, "amf_ue_context_release") ||
		!strings.Contains(roNames, "amf_ue_list") {
		t.Errorf("read-only tool set: %s", roNames)
	}
}

func TestAllNFsTogether(t *testing.T) {
	clearNFEnv(t)
	for _, m := range nf.All {
		t.Setenv(m.NF.Name+"_BASE_URL", "http://"+strings.ToLower(m.NF.Name)+".example")
	}
	s, enabled, err := NewMCPServer(Config{Name: "t"}, nf.All)
	if err != nil {
		t.Fatal(err)
	}
	if len(enabled) != len(nf.All) {
		t.Errorf("enabled %v", enabled)
	}
	if n := len(nftest.ListTools(t, s)); n != 56 {
		t.Errorf("registered %d tools, want 56", n)
	}
}
