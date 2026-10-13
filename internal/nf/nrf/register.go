// Package nrf exposes free5gc NRF SBI operations as MCP tools:
//
//	nnrf-nfm/v1   — NF instance list, get, deregister
//	nnrf-disc/v1  — NF discovery (search by type, SUPI, S-NSSAI)
package nrf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the NRF for the SBI client.
var NF = sbi.NF{Name: "NRF"}

// Register adds all NRF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerNFM(s, c)
	registerDiscovery(s, c)
}
