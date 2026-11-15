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

const paPrefix = "/npcf-policyauthorization/v1"

func registerPolicyAuth(s *server.MCPServer, c *sbi.Client) {
	addPcfAppSessionGet(s, c)
	addPcfAppSessionDelete(s, c)
}

func addPcfAppSessionGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("pcf_app_session_get",
			mcp.WithDescription(
				"Returns an application session context from the PCF. "+
					"Used by AF/NEF to inspect the policy authorization state for a media session. "+
					"Includes media components, QoS requirements, event subscriptions, "+
					"and the UE IP and DNN associated with this app session.",
			),
			mcp.WithString("app_session_id",
				mcp.Required(),
				mcp.Description("Application session ID assigned by the PCF."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "app_session_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/app-sessions/%s", paPrefix, url.PathEscape(id)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addPcfAppSessionDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("pcf_app_session_delete",
			mcp.WithDescription(
				"Deletes an application session context at the PCF. "+
					"This releases the policy authorization for the AF media session, "+
					"removing any associated PCC rules and QoS flows from the PDU session. "+
					"body may include termination cause.",
			),
			mcp.WithString("app_session_id",
				mcp.Required(),
				mcp.Description("Application session ID to delete."),
			),
			mcp.WithObject("body",
				mcp.Description("EventsSubscReqData body (optional, may be empty {})."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "app_session_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			body := req.GetArguments()["body"]
			if body == nil {
				body = map[string]any{}
			}
			raw, apiErr := c.Post(ctx, fmt.Sprintf("%s/app-sessions/%s/delete", paPrefix, url.PathEscape(id)), body)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
