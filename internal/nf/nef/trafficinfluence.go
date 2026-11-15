package nef

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const tiPrefix = "/3gpp-traffic-influence/v1"

func registerTrafficInfluence(s *server.MCPServer, c *sbi.Client) {
	addNefTiSubscriptionsList(s, c)
	addNefTiSubscriptionGet(s, c)
	addNefTiSubscriptionDelete(s, c)
}

func addNefTiSubscriptionsList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_ti_subscriptions_list",
			mcp.WithDescription(
				"Lists all Traffic Influence (TI) subscriptions registered by an AF at the NEF. "+
					"Each subscription describes a traffic steering rule: "+
					"target UE (SUPI/GPSI/external group), DNN, S-NSSAI, "+
					"DNAI routing profile, temporal/spatial validity, and notification URI. "+
					"The NEF forwards accepted rules to the UDR for the SMF to act on.",
			),
			mcp.WithString("af_id",
				mcp.Required(),
				mcp.Description("AF instance identifier that owns the subscriptions."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			afID, err := toolutil.RequireString(req, "af_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/%s/subscriptions", tiPrefix, url.PathEscape(afID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNefTiSubscriptionGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_ti_subscription_get",
			mcp.WithDescription(
				"Returns a specific Traffic Influence subscription by AF ID and subscription ID. "+
					"Includes the full steering rule: target UEs, DNN, S-NSSAI, "+
					"DNAI list with routing profiles, N6 traffic routing info, "+
					"temporal validity, and event subscription details.",
			),
			mcp.WithString("af_id",
				mcp.Required(),
				mcp.Description("AF instance identifier."),
			),
			mcp.WithString("sub_id",
				mcp.Required(),
				mcp.Description("Traffic influence subscription ID."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			afID, err := toolutil.RequireString(req, "af_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			subID, err := toolutil.RequireString(req, "sub_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/%s/subscriptions/%s", tiPrefix, url.PathEscape(afID), url.PathEscape(subID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNefTiSubscriptionDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_ti_subscription_delete",
			mcp.WithDescription(
				"Deletes a Traffic Influence subscription from the NEF. "+
					"Removes the AF's steering rule and triggers the NEF to "+
					"delete the corresponding influence data from the UDR, "+
					"stopping the SMF from applying the traffic steering for new sessions.",
			),
			mcp.WithString("af_id",
				mcp.Required(),
				mcp.Description("AF instance identifier."),
			),
			mcp.WithString("sub_id",
				mcp.Required(),
				mcp.Description("Traffic influence subscription ID to delete."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			afID, err := toolutil.RequireString(req, "af_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			subID, err := toolutil.RequireString(req, "sub_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Delete(ctx,
				fmt.Sprintf("%s/%s/subscriptions/%s", tiPrefix, url.PathEscape(afID), url.PathEscape(subID)),
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
