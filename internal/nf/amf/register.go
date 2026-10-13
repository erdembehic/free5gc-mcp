// Package amf exposes free5gc AMF SBI operations as MCP tools:
//
//	namf-oam/v1  — registered UE contexts (observability)
//	namf-mt/v1   — UE domain selection info
//	namf-comm/v1 — N1N2 message status, UE context release
package amf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the AMF for the SBI client.
var NF = sbi.NF{Name: "AMF"}

// Register adds all AMF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerOAM(s, c)
	registerMT(s, c)
	registerComm(s, c)
}
