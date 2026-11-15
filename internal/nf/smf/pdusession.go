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

const pduPrefix = "/nsmf-pdusession/v1"

func registerPDUSession(s *server.MCPServer, c *sbi.Client) {
	addSmfSmContextRelease(s, c)
}

func addSmfSmContextRelease(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("smf_sm_context_release",
			mcp.WithDescription(
				"Releases an SM context, terminating the corresponding PDU session. "+
					"This causes the SMF to release UPF resources (PFCP session deletion), "+
					"notify the AMF, and remove the UE's IP address allocation. "+
					"Use with caution — this disconnects the UE from the data network.",
			),
			mcp.WithString("sm_context_ref",
				mcp.Required(),
				mcp.Description("SM context reference to release."),
			),
			mcp.WithObject("body",
				mcp.Description("SmContextReleaseData body with optional 'cause' field."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ref, err := toolutil.RequireString(req, "sm_context_ref")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			body := req.GetArguments()["body"]
			if body == nil {
				body = map[string]any{}
			}
			raw, apiErr := c.Post(ctx, fmt.Sprintf("%s/sm-contexts/%s/release", pduPrefix, url.PathEscape(ref)), body)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
