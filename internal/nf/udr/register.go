// Package udr exposes free5gc UDR SBI operations as MCP tools:
//
//	nudr-dr/v2 subscription-data — provisioned data (AM/SM), auth subscription, SMF registrations
//	nudr-dr/v2 policy-data       — UE AM/SM policy data, UE policy set, BDT policy data
//	nudr-dr/v2 application-data  — PFDs, traffic influence data
package udr

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the UDR for the SBI client.
var NF = sbi.NF{Name: "UDR"}

// Register adds all UDR tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerSubscription(s, c)
	registerPolicyData(s, c)
	registerAppData(s, c)
}
