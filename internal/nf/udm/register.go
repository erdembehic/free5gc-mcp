// Package udm exposes free5gc UDM SBI operations as MCP tools:
//
//	nudm-sdm/v2   — subscriber data management (am-data, sm-data, nssai, smf-select-data, ue-context-in-smf)
//	nudm-uecm/v1  — UE context management (AMF 3GPP access registration)
package udm

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// NF describes the UDM for the SBI client.
var NF = sbi.NF{Name: "UDM"}

// Register adds all UDM tools to the server.
func Register(s *server.MCPServer, c *sbi.Client) {
	registerSDM(s, c)
	registerUECM(s, c)
}
