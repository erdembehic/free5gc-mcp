package udr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const drPrefix = "/nudr-dr/v2"

func registerSubscription(s *server.MCPServer, c *sbi.Client) {
	addUdrProvisionedDataGet(s, c)
	addUdrAmSubscriptionDataGet(s, c)
	addUdrSmSubscriptionDataGet(s, c)
	addUdrAuthSubscriptionGet(s, c)
	addUdrSmfRegistrationsGet(s, c)
}

func addUdrProvisionedDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_provisioned_data_get",
			mcp.WithDescription(
				"Returns all provisioned subscription data for a UE from the UDR. "+
					"Aggregates AM data, SM data, SMF selection data, SMS data, "+
					"SMS management data, and trace data for the given PLMN. "+
					"Use this for a complete view of what is stored in the UDR for a subscriber.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI (e.g. imsi-001010000000001)."),
			),
			mcp.WithString("serving_plmn_id",
				mcp.Required(),
				mcp.Description("Serving PLMN ID (e.g. 00101)."),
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
			plmn, err := toolutil.RequireString(req, "serving_plmn_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/subscription-data/%s/%s/provisioned-data", drPrefix, url.PathEscape(ueID), url.PathEscape(plmn)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrAmSubscriptionDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_am_subscription_data_get",
			mcp.WithDescription(
				"Returns Access and Mobility provisioned subscription data for a UE from the UDR. "+
					"Includes subscribed UE-AMBR, subscribed S-NSSAIs, RFSP index, "+
					"service area restrictions, and mobility restriction list. "+
					"This is the raw stored record that the UDM reads during AM subscription fetches.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI."),
			),
			mcp.WithString("serving_plmn_id",
				mcp.Required(),
				mcp.Description("Serving PLMN ID (e.g. 00101)."),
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
			plmn, err := toolutil.RequireString(req, "serving_plmn_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/subscription-data/%s/%s/provisioned-data/am-data",
					drPrefix, url.PathEscape(ueID), url.PathEscape(plmn)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrSmSubscriptionDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_sm_subscription_data_get",
			mcp.WithDescription(
				"Returns Session Management provisioned subscription data for a UE from the UDR. "+
					"Includes DNN configurations, default QoS, session AMBR, "+
					"PDU session types, and SSC modes. "+
					"This is the raw record the UDM reads during SM subscription fetches.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI."),
			),
			mcp.WithString("serving_plmn_id",
				mcp.Required(),
				mcp.Description("Serving PLMN ID (e.g. 00101)."),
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
			plmn, err := toolutil.RequireString(req, "serving_plmn_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/subscription-data/%s/%s/provisioned-data/sm-data",
					drPrefix, url.PathEscape(ueID), url.PathEscape(plmn)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrAuthSubscriptionGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_auth_subscription_get",
			mcp.WithDescription(
				"Returns the authentication subscription record for a UE from the UDR. "+
					"Includes the authentication method (5G-AKA or EAP-AKA'), "+
					"SUPI, sequence number (SQN), authentication management field (AMF), "+
					"and K/OPc values (admin access only). "+
					"Used by AUSF and UDM during authentication.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI."),
			),
			mcp.WithString("serving_plmn_id",
				mcp.Required(),
				mcp.Description("Serving PLMN ID (e.g. 00101)."),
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
			plmn, err := toolutil.RequireString(req, "serving_plmn_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/subscription-data/%s/%s/authentication-subscription",
					drPrefix, url.PathEscape(ueID), url.PathEscape(plmn)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrSmfRegistrationsGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_smf_registrations_get",
			mcp.WithDescription(
				"Returns the SMF PDU session registrations stored in the UDR for a UE. "+
					"Lists each PDU session with its SMF NF instance ID, DNN, S-NSSAI, "+
					"and access type. The UDM reads these during UECM queries.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI."),
			),
			mcp.WithString("serving_plmn_id",
				mcp.Required(),
				mcp.Description("Serving PLMN ID (e.g. 00101)."),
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
			plmn, err := toolutil.RequireString(req, "serving_plmn_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/subscription-data/%s/%s/smf-registrations", drPrefix, url.PathEscape(ueID), url.PathEscape(plmn)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
