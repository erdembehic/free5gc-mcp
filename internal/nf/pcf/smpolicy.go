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

const smPrefix = "/npcf-smpolicycontrol/v1"

func registerSMPolicy(s *server.MCPServer, c *sbi.Client) {
	addPcfSmPolicyGet(s, c)
	addPcfSmPolicyDelete(s, c)
}

func addPcfSmPolicyGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("pcf_sm_policy_get",
			mcp.WithDescription(
				"Returns the Session Management (SM) policy for a given SM policy ID. "+
					"Includes PCC rules (QoS, charging, gating), session rules (authorized AMBR, "+
					"default QoS), usage monitoring keys, policy control request triggers, "+
					"and online/offline charging parameters.",
			),
			mcp.WithString("sm_policy_id",
				mcp.Required(),
				mcp.Description("SM policy ID assigned by the PCF during PDU session establishment."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "sm_policy_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/sm-policies/%s", smPrefix, url.PathEscape(id)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addPcfSmPolicyDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("pcf_sm_policy_delete",
			mcp.WithDescription(
				"Deletes an SM policy association at the PCF. "+
					"This terminates the policy control for the corresponding PDU session. "+
					"The SMF will stop receiving policy updates for this session. "+
					"Requires a SmPolicyDeleteData body with termination cause.",
			),
			mcp.WithString("sm_policy_id",
				mcp.Required(),
				mcp.Description("SM policy ID to delete."),
			),
			mcp.WithObject("body",
				mcp.Required(),
				mcp.Description("SmPolicyDeleteData body with 'cause' field (e.g. {\"cause\": \"UE_SESSION_TERMINATION\"})."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "sm_policy_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			body := req.GetArguments()["body"]
			if body == nil {
				body = map[string]any{}
			}
			raw, apiErr := c.Post(ctx, fmt.Sprintf("%s/sm-policies/%s/delete", smPrefix, url.PathEscape(id)), body)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
