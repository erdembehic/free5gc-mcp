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

func registerPolicyData(s *server.MCPServer, c *sbi.Client) {
	addUdrUeAmPolicyDataGet(s, c)
	addUdrUeSmPolicyDataGet(s, c)
	addUdrUePolicySetGet(s, c)
	addUdrBdtPolicyDataList(s, c)
}

func addUdrUeAmPolicyDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_ue_am_policy_data_get",
			mcp.WithDescription(
				"Returns the AM policy data stored in the UDR for a UE. "+
					"Includes subscribed UE AMBR policy, RFSP index, "+
					"service area restrictions, and subscribed S-NSSAIs for policy control. "+
					"The PCF reads this during AM policy association creation.",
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
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/policy-data/ues/%s/am-data", drPrefix, url.PathEscape(ueID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrUeSmPolicyDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_ue_sm_policy_data_get",
			mcp.WithDescription(
				"Returns the SM policy data stored in the UDR for a UE. "+
					"Includes subscribed session AMBR, default QoS, "+
					"usage monitoring data, and DNN+S-NSSAI specific policy info. "+
					"The PCF reads this during SM policy association creation. "+
					"free5gc returns the record only when it holds an entry for the given S-NSSAI and DNN.",
			),
			mcp.WithString("ue_id",
				mcp.Required(),
				mcp.Description("UE identifier — SUPI or GPSI."),
			),
			mcp.WithString("snssai",
				mcp.Required(),
				mcp.Description("S-NSSAI as JSON, e.g. {\"sst\":1,\"sd\":\"010203\"}."),
			),
			mcp.WithString("dnn",
				mcp.Required(),
				mcp.Description("DNN (Data Network Name), e.g. \"internet\"."),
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
			snssai, err := toolutil.RequireString(req, "snssai")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			dnn, err := toolutil.RequireString(req, "dnn")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/policy-data/ues/%s/sm-data", drPrefix, url.PathEscape(ueID)),
				url.Values{"snssai": {snssai}, "dnn": {dnn}},
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrUePolicySetGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_ue_policy_set_get",
			mcp.WithDescription(
				"Returns the UE policy set stored in the UDR for a UE. "+
					"Includes URSP rules (UE Route Selection Policy) and ANDSP rules "+
					"that the PCF delivers to the UE via the AMF over NAS. "+
					"The PCF reads this during UE policy association creation.",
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
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/policy-data/ues/%s/ue-policy-set", drPrefix, url.PathEscape(ueID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrBdtPolicyDataList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_bdt_policy_data_list",
			mcp.WithDescription(
				"Returns all Background Data Transfer (BDT) policy data from the UDR. "+
					"Lists BDT reference IDs with their transfer policies, "+
					"network area info, and time windows. "+
					"Used by the PCF to enforce BDT policies for AF-sponsored transfers.",
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/policy-data/bdt-data", drPrefix), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
