package amf

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const mtPrefix = "/namf-mt/v1"

func registerMT(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("amf_ue_context_get",
			mcp.WithDescription(
				"Returns domain selection info for a UE by ueContextId (SUPI, GUTI, or TMSI). "+
					"Includes access type (3GPP/non-3GPP), RAT type, last activity time, "+
					"and VoPS (Voice over PS) support flags. "+
					"Use info_class to filter: 'TADS' for target access domain selection, "+
					"empty for all available info.",
			),
			mcp.WithString("ue_context_id",
				mcp.Required(),
				mcp.Description("UE context identifier: SUPI (imsi-<digits>), "+
					"GUTI (<mcc><mnc>-<tmsi>), or AMF-assigned ueContextId."),
			),
			mcp.WithString("info_class",
				mcp.Description("Optional info class filter (e.g. 'TADS')."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ueCtxID, err := toolutil.RequireString(req, "ue_context_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			params := url.Values{}
			if ic := req.GetString("info_class", ""); ic != "" {
				params.Set("info-class", ic)
			}
			var qp url.Values
			if len(params) > 0 {
				qp = params
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/ue-contexts/%s", mtPrefix, url.PathEscape(ueCtxID)), qp)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
