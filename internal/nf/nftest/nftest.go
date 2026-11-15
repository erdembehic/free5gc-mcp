// Package nftest checks an NF tool package against a fake SBI server: every tool must call
// exactly its expected route, escape its arguments, validate required arguments and report
// SBI errors in the common payload format.
package nftest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// Route is the SBI request a tool is expected to send.
type Route struct {
	Method string
	Path   string
	Query  string
}

// Run executes all checks for one NF tool package.
func Run(t *testing.T, nf sbi.NF, register func(*server.MCPServer, *sbi.Client), routes map[string]Route) {
	t.Helper()
	h := harness{nf: nf, register: register, routes: routes}
	t.Run("EveryToolHasARoute", h.everyToolHasARoute)
	t.Run("Routes", h.toolRoutes)
	t.Run("ArgumentsCannotChangeTheRoute", h.argumentsCannotChangeTheRoute)
	t.Run("MissingRequiredArgument", h.missingRequiredArgument)
	t.Run("BlankRequiredArgument", h.blankRequiredArgument)
	t.Run("APIErrorPayload", h.apiErrorPayload)
	t.Run("Annotations", h.annotations)
}

type harness struct {
	nf       sbi.NF
	register func(*server.MCPServer, *sbi.Client)
	routes   map[string]Route
}

type backend struct {
	mu     sync.Mutex
	calls  []Route
	status int
	body   string
}

func (b *backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	b.calls = append(b.calls, Route{r.Method, r.URL.EscapedPath(), r.URL.RawQuery})
	status, body := b.status, b.body
	b.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write([]byte(body)); err != nil {
		panic(err)
	}
}

func (b *backend) take() []Route {
	b.mu.Lock()
	defer b.mu.Unlock()
	calls := b.calls
	b.calls = nil
	return calls
}

func (h harness) newServer(t *testing.T, status int, body string) (*server.MCPServer, *backend) {
	t.Helper()
	b := &backend{status: status, body: body}
	srv := httptest.NewServer(b)
	t.Cleanup(srv.Close)

	t.Setenv(h.nf.Name+"_BASE_URL", srv.URL)
	c, err := sbi.NewFromEnv(h.nf)
	if err != nil {
		t.Fatalf("NewFromEnv: %v", err)
	}
	s := server.NewMCPServer("test", "test", server.WithToolCapabilities(false))
	h.register(s, c)
	return s, b
}

// ListTools returns the tools registered on s, sorted by name.
func ListTools(t *testing.T, s *server.MCPServer) []mcp.Tool {
	t.Helper()
	msg := s.HandleMessage(context.Background(), json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	resp, ok := msg.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("tools/list: unexpected response %#v", msg)
	}
	var tools []mcp.Tool
	switch list := resp.Result.(type) {
	case mcp.ListToolsResult:
		tools = list.Tools
	case *mcp.ListToolsResult:
		tools = list.Tools
	default:
		t.Fatalf("tools/list: unexpected result %T", resp.Result)
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	return tools
}

// callTool invokes a tool and returns its text output and error flag.
func callTool(t *testing.T, s *server.MCPServer, name string, args map[string]any) (string, bool) {
	t.Helper()
	req, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := s.HandleMessage(context.Background(), req)
	resp, ok := msg.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("%s: unexpected response %#v", name, msg)
	}
	var res mcp.CallToolResult
	switch r := resp.Result.(type) {
	case mcp.CallToolResult:
		res = r
	case *mcp.CallToolResult:
		res = *r
	default:
		t.Fatalf("%s: unexpected result %T", name, resp.Result)
	}
	if len(res.Content) == 0 {
		t.Fatalf("%s: empty result", name)
	}
	text, ok := mcp.AsTextContent(res.Content[0])
	if !ok {
		t.Fatalf("%s: unexpected content %#v", name, res.Content[0])
	}
	return text.Text, res.IsError
}

// argsFor fills every parameter: strings with fill(name), objects with {}, numbers with 1, booleans with true.
func argsFor(tool mcp.Tool, fill func(name string) string) map[string]any {
	args := map[string]any{}
	for name, raw := range tool.InputSchema.Properties {
		prop, _ := raw.(map[string]any)
		switch prop["type"] {
		case "object":
			args[name] = map[string]any{}
		case "number", "integer":
			args[name] = 1
		case "boolean":
			args[name] = true
		default:
			args[name] = fill(name)
		}
	}
	return args
}

func identity(name string) string { return name }

func (h harness) everyToolHasARoute(t *testing.T) {
	s, _ := h.newServer(t, http.StatusOK, `{}`)
	tools := ListTools(t, s)
	for _, tool := range tools {
		if _, ok := h.routes[tool.Name]; !ok {
			t.Errorf("tool %s has no expected route", tool.Name)
		}
		if !strings.HasPrefix(tool.Name, strings.ToLower(h.nf.Name)+"_") {
			t.Errorf("tool %s does not carry the %s prefix", tool.Name, strings.ToLower(h.nf.Name))
		}
	}
	if len(tools) != len(h.routes) {
		t.Errorf("registered %d tools, expected routes for %d", len(tools), len(h.routes))
	}
}

func (h harness) toolRoutes(t *testing.T) {
	s, b := h.newServer(t, http.StatusOK, `{"ok":true}`)
	for _, tool := range ListTools(t, s) {
		want, ok := h.routes[tool.Name]
		if !ok {
			continue
		}
		text, isErr := callTool(t, s, tool.Name, argsFor(tool, identity))
		if isErr {
			t.Errorf("%s: unexpected error %s", tool.Name, text)
			continue
		}
		calls := b.take()
		if len(calls) != 1 {
			t.Errorf("%s: expected 1 SBI call, got %d", tool.Name, len(calls))
			continue
		}
		if calls[0] != want {
			t.Errorf("%s:\n got  %s %s?%s\n want %s %s?%s", tool.Name,
				calls[0].Method, calls[0].Path, calls[0].Query, want.Method, want.Path, want.Query)
		}
	}
}

func (h harness) argumentsCannotChangeTheRoute(t *testing.T) {
	s, b := h.newServer(t, http.StatusOK, `{}`)
	for _, tool := range ListTools(t, s) {
		want := h.routes[tool.Name]
		callTool(t, s, tool.Name, argsFor(tool, func(string) string { return "a/b?inj=1#f" }))
		for _, c := range b.take() {
			if strings.Contains(c.Query, "inj=1") || strings.Count(c.Path, "/") != strings.Count(want.Path, "/") {
				t.Errorf("%s: argument leaked into the URL: %s %s?%s", tool.Name, c.Method, c.Path, c.Query)
			}
		}

		_, isErr := callTool(t, s, tool.Name, argsFor(tool, func(string) string { return ".." }))
		for _, c := range b.take() {
			if hasDotSegment(c.Path) {
				t.Errorf("%s: dot segment reached the SBI: %s (isError=%v)", tool.Name, c.Path, isErr)
			}
		}
	}
}

func hasDotSegment(path string) bool {
	for _, seg := range strings.Split(path, "/") {
		if seg == ".." || strings.EqualFold(seg, "%2e%2e") {
			return true
		}
	}
	return false
}

func (h harness) missingRequiredArgument(t *testing.T) {
	s, b := h.newServer(t, http.StatusOK, `{}`)
	for _, tool := range ListTools(t, s) {
		if len(tool.InputSchema.Required) == 0 {
			continue
		}
		text, isErr := callTool(t, s, tool.Name, map[string]any{})
		if !isErr || !strings.Contains(text, `"code":"INVALID_ARGUMENT"`) {
			t.Errorf("%s: expected INVALID_ARGUMENT, got isError=%v %s", tool.Name, isErr, text)
		}
		if calls := b.take(); len(calls) != 0 {
			t.Errorf("%s: SBI was called despite missing arguments: %v", tool.Name, calls)
		}
	}
}

// blankRequiredArgument checks that an empty identifier never reaches the SBI, e.g. as the
// collection URL "/resource/" for a tool that should address "/resource/{id}".
func (h harness) blankRequiredArgument(t *testing.T) {
	s, b := h.newServer(t, http.StatusOK, `{}`)
	for _, tool := range ListTools(t, s) {
		for _, name := range tool.InputSchema.Required {
			prop, _ := tool.InputSchema.Properties[name].(map[string]any)
			if prop["type"] != "string" {
				continue
			}
			for _, blank := range []string{"", "  ", "\t"} {
				args := argsFor(tool, identity)
				args[name] = blank
				text, isErr := callTool(t, s, tool.Name, args)
				if calls := b.take(); len(calls) != 0 || !isErr {
					t.Errorf("%s: blank %q (%q) reached the SBI: %v (isError=%v) %s",
						tool.Name, name, blank, calls, isErr, text)
					continue
				}
				if !strings.Contains(text, `"code":"INVALID_ARGUMENT"`) {
					t.Errorf("%s: blank %q (%q) is not reported as INVALID_ARGUMENT: %s", tool.Name, name, blank, text)
				}
			}
		}
	}
}

func (h harness) apiErrorPayload(t *testing.T) {
	s, _ := h.newServer(t, http.StatusNotFound, `{"status":404,"cause":"CONTEXT_NOT_FOUND"}`)
	for _, tool := range ListTools(t, s) {
		text, isErr := callTool(t, s, tool.Name, argsFor(tool, identity))
		if !isErr {
			t.Errorf("%s: expected an error result", tool.Name)
			continue
		}
		var payload struct {
			Error    bool   `json:"error"`
			Code     string `json:"code"`
			Status   int    `json:"status"`
			Detail   string `json:"detail"`
			Endpoint string `json:"endpoint"`
		}
		if err := json.Unmarshal([]byte(text), &payload); err != nil {
			t.Errorf("%s: error payload is not JSON: %s", tool.Name, text)
			continue
		}
		if !payload.Error || payload.Code != h.nf.Name+"_API_ERROR" || payload.Status != http.StatusNotFound ||
			payload.Detail != "CONTEXT_NOT_FOUND" || payload.Endpoint == "" {
			t.Errorf("%s: unexpected error payload %s", tool.Name, text)
		}
	}
}

func (h harness) annotations(t *testing.T) {
	s, _ := h.newServer(t, http.StatusOK, `{}`)
	for _, tool := range ListTools(t, s) {
		a := tool.Annotations
		if a.ReadOnlyHint == nil || a.DestructiveHint == nil {
			t.Errorf("%s: readOnlyHint and destructiveHint must be set", tool.Name)
			continue
		}
		if *a.ReadOnlyHint && *a.DestructiveHint {
			t.Errorf("%s: a read-only tool cannot be destructive", tool.Name)
		}
		if want := h.routes[tool.Name]; *a.ReadOnlyHint && want.Method != http.MethodGet {
			t.Errorf("%s: read-only tool uses %s %s", tool.Name, want.Method, want.Path)
		}
	}
}
