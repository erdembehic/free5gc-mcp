// Package bsf exposes free5gc BSF SBI operations as MCP tools:
//
//	nbsf-management/v1 pcfBindings    — PCF session binding query/get/delete
//	nbsf-management/v1 pcf-ue-bindings — PCF UE policy binding list/delete
package bsf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the BSF for the SBI client.
var NF = sbi.NF{Name: "BSF"}

// Register adds all BSF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerPCFBindings(s, c)
	registerPCFUEBindings(s, c)
}
