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

const amPrefix = "/npcf-am-policy-control/v1"

func registerAMPolicy(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("pcf_am_policy_association_get",
			mcp.WithDescription(
				"Returns the AM policy association for a given policy association ID. "+
					"Includes the associated UE, policy control request triggers, "+
					"RFSP index, service area restrictions, UE AMBR, and "+
					"policy section identifiers currently active for this UE.",
			),
			mcp.WithString("pol_asso_id",
				mcp.Required(),
				mcp.Description("AM policy association ID assigned by the PCF."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "pol_asso_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/policies/%s", amPrefix, url.PathEscape(id)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
