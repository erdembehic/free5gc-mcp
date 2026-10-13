// Package nssf exposes free5gc NSSF SBI operations as MCP tools:
//
//	nnssf-nsselection/v2      — network slice information query
//	nnssf-nssaiavailability/v1 — NSSAI availability delete per NF instance
package nssf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the NSSF for the SBI client.
var NF = sbi.NF{Name: "NSSF"}

// Register adds all NSSF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerNSSelection(s, c)
	registerNSSAIAvailability(s, c)
}
