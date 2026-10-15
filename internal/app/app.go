// Package app wires the configured NFs into an MCP server and serves it over Streamable HTTP.
package app

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/nf"
	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

const (
	minAuthTokenLen = 16
	maxRequestBytes = 4 << 20
)

// Config holds the server settings read from the environment.
type Config struct {
	Name      string
	Version   string
	Addr      string
	AuthToken string
	ReadOnly  bool
}

// LoadConfig reads MCP_*, HOST and PORT.
func LoadConfig(version string) (Config, error) {
	cfg := Config{
		Name:      getenv("MCP_SERVER_NAME", "free5gc-mcp"),
		Version:   version,
		Addr:      getenv("HOST", "0.0.0.0") + ":" + getenv("PORT", "8000"),
		AuthToken: strings.TrimSpace(os.Getenv("MCP_AUTH_TOKEN")),
	}

	var err error
	if cfg.ReadOnly, err = boolEnv("MCP_READ_ONLY"); err != nil {
		return cfg, err
	}
	authDisabled, err := boolEnv("MCP_AUTH_DISABLED")
	if err != nil {
		return cfg, err
	}

	switch {
	case cfg.AuthToken != "" && len(cfg.AuthToken) < minAuthTokenLen:
		return cfg, fmt.Errorf("MCP_AUTH_TOKEN must be at least %d characters", minAuthTokenLen)
	case cfg.AuthToken == "" && !authDisabled:
		return cfg, errors.New("MCP_AUTH_TOKEN is required (set MCP_AUTH_DISABLED=true to run without authentication)")
	case cfg.AuthToken == "":
		slog.Warn("authentication disabled: anyone who can reach this server can call its tools")
	}
	return cfg, nil
}

// NewMCPServer registers the tools of every NF whose <NF>_BASE_URL is set. An NF that is set
// but misconfigured is an error rather than being skipped silently.
func NewMCPServer(cfg Config, modules []nf.Module) (*server.MCPServer, []string, error) {
	s := server.NewMCPServer(cfg.Name, cfg.Version,
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	var enabled []string
	for _, m := range modules {
		c, err := sbi.NewFromEnv(m.NF)
		if errors.Is(err, sbi.ErrNotConfigured) {
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("configure %s: %w", m.NF.Name, err)
		}
		m.Register(s, c)
		enabled = append(enabled, m.NF.Name)
	}
	if len(enabled) == 0 {
		return nil, nil, errors.New("no NF configured: set at least one <NF>_BASE_URL")
	}

	if cfg.ReadOnly {
		slog.Info("read-only mode", "removed_tools", RemoveWriteTools(s))
	}
	return s, enabled, nil
}

// NewHandler serves /mcp (Streamable HTTP, protected by the bearer token) and /health.
func NewHandler(cfg Config, s *server.MCPServer, health map[string]any) http.Handler {
	streamable := server.NewStreamableHTTPServer(s, server.WithStateLess(true))
	protected := requireToken(cfg.AuthToken, limitBody(streamable))

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler(health))
	mux.Handle("/mcp", protected)
	mux.Handle("/mcp/", protected)
	return mux
}

// requireToken enforces "Authorization: Bearer <token>"; an empty token disables the check.
func requireToken(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	want := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(bearerToken(r.Header.Get("Authorization"))), want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="mcp"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// limitBody caps the request body so an oversized MCP message cannot exhaust memory.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
		next.ServeHTTP(w, r)
	})
}

// bearerToken extracts the credentials of an Authorization header whose scheme is "Bearer"
// (case-insensitive, RFC 7235); it returns "" for any other header.
func bearerToken(header string) string {
	scheme, cred, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return cred
}

// RemoveWriteTools deletes every tool not annotated as read-only and returns their names.
func RemoveWriteTools(s *server.MCPServer) []string {
	msg := s.HandleMessage(context.Background(), json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	resp, ok := msg.(mcp.JSONRPCResponse)
	if !ok {
		return nil
	}
	var tools []mcp.Tool
	switch list := resp.Result.(type) {
	case mcp.ListToolsResult:
		tools = list.Tools
	case *mcp.ListToolsResult:
		tools = list.Tools
	}

	var names []string
	for _, t := range tools {
		if t.Annotations.ReadOnlyHint == nil || !*t.Annotations.ReadOnlyHint {
			names = append(names, t.Name)
		}
	}
	s.DeleteTools(names...)
	return names
}

// Serve runs the HTTP server until SIGINT/SIGTERM, then shuts down gracefully.
func Serve(cfg Config, handler http.Handler) error {
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func healthHandler(info map[string]any) http.HandlerFunc {
	body, err := json.Marshal(info)
	if err != nil {
		body = []byte(`{"status":"healthy"}`)
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, werr := w.Write(body); werr != nil {
			slog.Debug("write health response", "error", werr)
		}
	}
}

// LogLevel maps LOG_LEVEL to a slog level (default INFO).
func LogLevel() slog.Level {
	switch strings.ToUpper(os.Getenv("LOG_LEVEL")) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARNING", "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func getenv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func boolEnv(key string) (bool, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: invalid boolean %q", key, v)
	}
	return b, nil
}
