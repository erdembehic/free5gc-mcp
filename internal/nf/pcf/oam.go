package pcf

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const oamPrefix = "/npcf-oam/v1"

func registerOAM(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("pcf_am_policy_get",
			mcp.WithDescription(
				"Returns the Access and Mobility (AM) policy for a UE identified by SUPI. "+
					"Includes policy association ID, service area restrictions, "+
					"RFSP index, UE AMBR, and any policy control request triggers. "+
					"Use this for observability of the current AM policy in effect. "+
					"Unavailable when the NRF enforces OAuth2: free5gc PCF cannot advertise npcf-oam, "+
					"so the NRF never issues a token for it.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier (e.g. imsi-001010000000001)."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/am-policy/%s", oamPrefix, url.PathEscape(supi)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
