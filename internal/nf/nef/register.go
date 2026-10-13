// Package nef exposes free5gc NEF SBI operations as MCP tools:
//
//	3gpp-traffic-influence/v1 — TI subscription list/get/delete
//	nnef-pfdmanagement/v1     — PFD application list/get (NEF-internal store)
//	3gpp-pfd-management/v1   — PFD transaction list/get/delete (AF/SCS-facing)
package nef

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the NEF for the SBI client.
var NF = sbi.NF{Name: "NEF", ScopeOverrides: map[string]string{"3gpp-pfd-management": "nnef-pfdmanagement"}}

// Register adds all NEF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerTrafficInfluence(s, c)
	registerPFD(s, c)
}
