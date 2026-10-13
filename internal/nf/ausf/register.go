// Package ausf exposes free5gc AUSF SBI operations as MCP tools:
//
//	nausf-auth/v1 — UE authentication initiation
package ausf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the AUSF for the SBI client.
var NF = sbi.NF{Name: "AUSF"}

// Register adds all AUSF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerUEAuth(s, c)
}
