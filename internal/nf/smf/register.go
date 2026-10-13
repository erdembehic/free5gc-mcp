// Package smf exposes free5gc SMF SBI operations as MCP tools:
//
//	nsmf-oam/v1         — UE PDU session info, user plane topology
//	nsmf-pdusession/v1  — SM context release
//	upi/v1              — User plane nodes and links
package smf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the SMF for the SBI client.
var NF = sbi.NF{Name: "SMF", ScopeOverrides: map[string]string{"upi": "nsmf-oam"}}

// Register adds all SMF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerOAM(s, c)
	registerPDUSession(s, c)
	registerUPI(s, c)
}
