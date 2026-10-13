// free5gc-mcp serves free5gc NF SBI operations as MCP tools over Streamable HTTP (2025-03-26).
//
// Every NF whose <NF>_BASE_URL is set (AMF, SMF, NRF, PCF, UDM, UDR, AUSF, NSSF, BSF, CHF,
// NEF) is exposed on one /mcp endpoint; set a single base URL to run a per-NF server.
// See README.md for all environment variables.
package main

import (
	"log/slog"
	"os"

	"github.com/erdembehic/free5gc-mcp/internal/app"
	"github.com/erdembehic/free5gc-mcp/internal/nf"
)

var version = "dev"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: app.LogLevel()})))
	if err := run(); err != nil {
		slog.Error("free5gc-mcp stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := app.LoadConfig(version)
	if err != nil {
		return err
	}
	s, enabled, err := app.NewMCPServer(cfg, nf.All)
	if err != nil {
		return err
	}

	slog.Info("free5gc-mcp starting",
		"addr", cfg.Addr,
		"server", cfg.Name,
		"version", version,
		"nfs", enabled,
		"read_only", cfg.ReadOnly,
		"auth", cfg.AuthToken != "",
	)
	health := map[string]any{"status": "healthy", "server": cfg.Name, "version": version, "nfs": enabled}
	return app.Serve(cfg, app.NewHandler(cfg, s, health))
}
