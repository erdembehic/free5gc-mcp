// Package pcf exposes free5gc PCF SBI operations as MCP tools:
//
//	npcf-oam/v1                 — AM policy lookup by SUPI
//	npcf-am-policy-control/v1  — AM policy association get
//	npcf-smpolicycontrol/v1    — SM policy get/delete
//	npcf-policyauthorization/v1 — App session get/delete
package pcf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the PCF for the SBI client.
var NF = sbi.NF{Name: "PCF"}

// Register adds all PCF tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerOAM(s, c)
	registerAMPolicy(s, c)
	registerSMPolicy(s, c)
	registerPolicyAuth(s, c)
}
