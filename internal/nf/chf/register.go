// Package chf exposes free5gc CHF SBI operations as MCP tools:
//
//	nchf-convergedcharging/v3   — charging session update/release
//
// nchf-offlineonlycharging/v1 and nchf-spendinglimitcontrol/v1 return 501 in free5gc and are not exposed.
package chf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the CHF for the SBI client.
var NF = sbi.NF{Name: "CHF"}

// Register adds all CHF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerConvergedCharging(s, c)
}
