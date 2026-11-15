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

const sdmPrefix = "/nudm-sdm/v2"

func registerSDM(s *server.MCPServer, c *sbi.Client) {
	addUdmSubscriberDataGet(s, c)
	addUdmAmDataGet(s, c)
	addUdmSmDataGet(s, c)
	addUdmNssaiGet(s, c)
	addUdmSmfSelectDataGet(s, c)
	addUdmUeContextInSmfGet(s, c)
}

func addUdmSubscriberDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_subscriber_data_get",
			mcp.WithDescription(
				"Returns several subscription data sets for a UE identified by SUPI in one response "+
					"(e.g. AM, SMF_SEL, SM, TRACE), as selected by dataset_names. "+
					"Use this for a full subscription profile overview.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier (e.g. imsi-001010000000001)."),
			),
			mcp.WithString("dataset_names",
				mcp.Required(),
				mcp.Description("Comma-separated data sets (TS 29.503 DataSetName), e.g. \"AM,SMF_SEL,SM\"."),
			),
			mcp.WithString("plmn_id",
				mcp.Description("Serving PLMN as JSON, e.g. {\"mcc\":\"208\",\"mnc\":\"93\"}. "+
					"free5gc looks the data up per PLMN, so omitting it usually returns DATA_NOT_FOUND."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			datasets, err := toolutil.RequireString(req, "dataset_names")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			params := plmnParams(req)
			params.Set("dataset-names", datasets)
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s", sdmPrefix, url.PathEscape(supi)), params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdmAmDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_am_data_get",
			mcp.WithDescription(
				"Returns Access and Mobility (AM) subscription data for a UE. "+
					"Includes subscribed UE AMBR, subscribed S-NSSAIs, "+
					"RFSP index, service area restrictions, and UE usage type. "+
					"Used by AMF during registration.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier."),
			),
			mcp.WithString("plmn_id",
				mcp.Description("Serving PLMN as JSON, e.g. {\"mcc\":\"208\",\"mnc\":\"93\"}. "+
					"free5gc looks the data up per PLMN, so omitting it usually returns DATA_NOT_FOUND."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s/am-data", sdmPrefix, url.PathEscape(supi)), plmnParams(req))
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdmSmDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_sm_data_get",
			mcp.WithDescription(
				"Returns Session Management (SM) subscription data for a UE. "+
					"Includes DNN configurations, default 5QI, session AMBR, "+
					"PDU session types, and SSC modes per S-NSSAI+DNN combination. "+
					"Used by SMF during PDU session establishment.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier."),
			),
			mcp.WithString("plmn_id",
				mcp.Description("Serving PLMN as JSON, e.g. {\"mcc\":\"208\",\"mnc\":\"93\"}. "+
					"free5gc looks the data up per PLMN, so omitting it usually returns DATA_NOT_FOUND."),
			),
			mcp.WithString("single_nssai",
				mcp.Description("S-NSSAI as JSON (e.g. {\"sst\":1,\"sd\":\"010203\"}); required by free5gc."),
			),
			mcp.WithString("dnn",
				mcp.Description("DNN (Data Network Name) filter, e.g. \"internet\". Optional."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			params := plmnParams(req)
			if v := req.GetString("single_nssai", ""); v != "" {
				params.Set("single-nssai", v)
			}
			if v := req.GetString("dnn", ""); v != "" {
				params.Set("dnn", v)
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s/sm-data", sdmPrefix, url.PathEscape(supi)), params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdmNssaiGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_nssai_get",
			mcp.WithDescription(
				"Returns the subscribed Network Slice Selection Assistance Information (NSSAI) for a UE. "+
					"Lists all S-NSSAIs the subscriber is allowed to use. "+
					"Used by AMF and NSSF for slice selection.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier."),
			),
			mcp.WithString("plmn_id",
				mcp.Description("Serving PLMN as JSON, e.g. {\"mcc\":\"208\",\"mnc\":\"93\"}. "+
					"free5gc looks the data up per PLMN, so omitting it usually returns DATA_NOT_FOUND."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s/nssai", sdmPrefix, url.PathEscape(supi)), plmnParams(req))
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdmSmfSelectDataGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_smf_select_data_get",
			mcp.WithDescription(
				"Returns SMF selection subscription data for a UE. "+
					"Includes the list of subscribed S-NSSAIs and DNN combinations "+
					"that the UE is allowed to use, used by AMF to select the correct SMF.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier."),
			),
			mcp.WithString("plmn_id",
				mcp.Description("Serving PLMN as JSON, e.g. {\"mcc\":\"208\",\"mnc\":\"93\"}. "+
					"free5gc looks the data up per PLMN, so omitting it usually returns DATA_NOT_FOUND."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s/smf-select-data", sdmPrefix, url.PathEscape(supi)), plmnParams(req))
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdmUeContextInSmfGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udm_ue_context_in_smf_get",
			mcp.WithDescription(
				"Returns the UE context in SMF data for a subscriber. "+
					"Lists active PDU sessions with their SMF IDs, DNN, S-NSSAI, "+
					"and PDU session IDs. Useful for correlating sessions across NFs.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supi, err := toolutil.RequireString(req, "supi")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/%s/ue-context-in-smf-data", sdmPrefix, url.PathEscape(supi)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

// plmnParams returns the plmn-id query parameter when the caller supplied one.
func plmnParams(req mcp.CallToolRequest) url.Values {
	params := url.Values{}
	if p := req.GetString("plmn_id", ""); p != "" {
		params.Set("plmn-id", p)
	}
	return params
}
