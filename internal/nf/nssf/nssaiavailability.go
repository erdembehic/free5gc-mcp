package nssf

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const availPrefix = "/nnssf-nssaiavailability/v1"

func registerNSSAIAvailability(s *server.MCPServer, c *sbi.Client) {
	addNssfNssaiAvailabilityDelete(s, c)
}

func addNssfNssaiAvailabilityDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nssf_nssai_availability_delete",
			mcp.WithDescription(
				"Removes the NSSAI availability registration for an NF instance from the NSSF. "+
					"The NF will no longer appear as a supported slice provider for the TAIs "+
					"it previously registered. Use when decommissioning an AMF instance "+
					"or cleaning up stale registrations.",
			),
			mcp.WithString("nf_id",
				mcp.Required(),
				mcp.Description("NF instance ID (UUID) whose NSSAI availability to delete."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			nfID, err := toolutil.RequireString(req, "nf_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Delete(ctx,
				fmt.Sprintf("%s/nssai-availability/%s", availPrefix, url.PathEscape(nfID)),
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
