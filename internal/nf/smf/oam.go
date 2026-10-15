package smf

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const oamPrefix = "/nsmf-oam/v1"

func registerOAM(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("smf_ue_pdu_session_info_get",
			mcp.WithDescription(
				"Returns PDU session info for a specific SM context identified by smContextRef. "+
					"Response includes SUPI, PDU session ID, DNN, S-NSSAI (SST/SD), "+
					"access type, PDU address, session rules, and UP connection state.",
			),
			mcp.WithString("sm_context_ref",
				mcp.Required(),
				mcp.Description("SM context reference as assigned by the SMF (returned during PDU session establishment)."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ref, err := toolutil.RequireString(req, "sm_context_ref")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/ue-pdu-session-info/%s", oamPrefix, url.PathEscape(ref)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("smf_user_plane_info_get",
			mcp.WithDescription(
				"Returns the SMF user plane topology: all UPF nodes with their "+
					"node IDs, interfaces (N3/N9/N6), DNN configurations, and "+
					"the links between them. "+
					"This reflects the UPF topology configured in smfcfg.yaml.",
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, err := c.Get(ctx, oamPrefix+"/user-plane-info/", nil)
			if err != nil {
				return toolutil.Error(err), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
