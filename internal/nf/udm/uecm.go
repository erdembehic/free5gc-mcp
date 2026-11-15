package udm

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const uecmPrefix = "/nudm-uecm/v1"

func registerUECM(s *server.MCPServer, c *sbi.Client) {
	addUdmAmf3gppRegistrationGet(s, c)
}

func addUdmAmf3gppRegistrationGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_amf_3gpp_registration_get",
			mcp.WithDescription(
				"Returns the 3GPP AMF registration for a UE. "+
					"Includes the serving AMF ID, GUAMI, PEI, serving network, "+
					"and registration time. Shows where the UE is currently registered over 3GPP access.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ueID, err := toolutil.RequireString(req, "ue_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s/registrations/amf-3gpp-access", uecmPrefix, url.PathEscape(ueID)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
