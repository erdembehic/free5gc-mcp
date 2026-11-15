package chf

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const ccPrefix = "/nchf-convergedcharging/v3"

func registerConvergedCharging(s *server.MCPServer, c *sbi.Client) {
	addChfChargingDataRelease(s, c)
	addChfChargingDataUpdate(s, c)
}

func addChfChargingDataRelease(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("chf_charging_data_release",
			mcp.WithDescription(
				"Releases a converged (online/offline) charging data session at the CHF. "+
					"Terminates quota management for the PDU session identified by the "+
					"charging data reference. Called by the SMF at PDU session release. "+
					"The request body (ChargingDataRequest) should include the subscriber identifier "+
					"and final used units; pass {} if terminating without usage report.",
			),
			mcp.WithString("charging_data_ref",
				mcp.Required(),
				mcp.Description("Charging data reference returned at session creation."),
			),
			mcp.WithObject("body",
				mcp.Description("ChargingDataRequest body. Pass {} if no final usage report is needed."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ref, err := toolutil.RequireString(req, "charging_data_ref")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			body := req.GetArguments()["body"]
			if body == nil {
				body = map[string]any{}
			}
			raw, apiErr := c.Post(ctx,
				fmt.Sprintf("%s/chargingdata/%s/release", ccPrefix, url.PathEscape(ref)),
				body,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addChfChargingDataUpdate(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("chf_charging_data_update",
			mcp.WithDescription(
				"Sends an interim charging update to the CHF for an active converged charging session. "+
					"Reports used service units and requests quota re-authorization. "+
					"Returns a new ChargingDataResponse with updated granted units and validity times. "+
					"Used by the SMF for periodic quota refresh or triggered updates.",
			),
			mcp.WithString("charging_data_ref",
				mcp.Required(),
				mcp.Description("Charging data reference returned at session creation."),
			),
			mcp.WithObject("body",
				mcp.Required(),
				mcp.Description(
					"ChargingDataRequest body with multipleUnitUsage reporting used units "+
						"and subscriberIdentifier (e.g. {\"subscriberIdentifier\":\"imsi-001010000000001\", "+
						"\"multipleUnitUsage\":[{\"ratingGroup\":1,\"usedUnitContainer\":[{\"totalVolume\":1024}]}]}).",
				),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ref, err := toolutil.RequireString(req, "charging_data_ref")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			body := req.GetArguments()["body"]
			if body == nil {
				body = map[string]any{}
			}
			raw, apiErr := c.Post(ctx,
				fmt.Sprintf("%s/chargingdata/%s/update", ccPrefix, url.PathEscape(ref)),
				body,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
