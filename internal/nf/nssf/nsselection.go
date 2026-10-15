package nssf

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const nsselPrefix = "/nnssf-nsselection/v2"

// nfTypeEnum lists NF types accepted by the NSSF ns-selection endpoint.
const nfTypeEnum = "NRF, UDM, AMF, SMF, AUSF, NEF, PCF, SMSF, NSSF, UDR, LMF, GMLC, " +
	"5G_EIR, SEPP, UPF, N3IWF, AF, UDSF, BSF, CHF, NWDAF"

func registerNSSelection(s *server.MCPServer, c *sbi.Client) {
	addNssfNetworkSliceInfoGet(s, c)
}

func addNssfNetworkSliceInfoGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nssf_network_slice_info_get",
			mcp.WithDescription(
				"Queries the NSSF for authorized network slice information. "+
					"Returns allowed NSSAI, configured NSSAI, and target AMF set for a UE "+
					"based on the requesting NF type, NF instance ID, and location (TAI or Home PLMN). "+
					"Optionally include a slice-info-request to simulate registration, "+
					"PDU session, or UE configuration update slice selection. "+
					"Used by AMF during registration and PDU session establishment.",
			),
			mcp.WithString("nf_type",
				mcp.Required(),
				mcp.Description("Type of the requesting NF. Enum: "+nfTypeEnum+"."),
			),
			mcp.WithString("nf_id",
				mcp.Required(),
				mcp.Description("NF instance ID of the requesting NF (UUID format)."),
			),
			mcp.WithString("tai",
				mcp.Description(
					"Tracking Area Identity as JSON "+
						"(e.g. {\"plmnId\":{\"mcc\":\"001\",\"mnc\":\"01\"},\"tac\":\"000001\"}). "+
						"Required if home_plmn_id is not provided.",
				),
			),
			mcp.WithString("home_plmn_id",
				mcp.Description(
					"Home PLMN ID as JSON (e.g. {\"mcc\":\"001\",\"mnc\":\"01\"}). "+
						"Required if tai is not provided.",
				),
			),
			mcp.WithString("slice_info_for_registration",
				mcp.Description(
					"SliceInfoForRegistration as JSON. "+
						"Contains requested NSSAI and mapping of configured NSSAI. Optional.",
				),
			),
			mcp.WithString("slice_info_for_pdu_session",
				mcp.Description(
					"SliceInfoForPDUSession as JSON. "+
						"Contains S-NSSAI and DNN for PDU session slice selection. Optional.",
				),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		nssfNetworkSliceInfoHandler(c),
	)
}

func nssfNetworkSliceInfoHandler(c *sbi.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		nfType, err := toolutil.RequireString(req, "nf_type")
		if err != nil {
			return toolutil.InvalidArgument(err), nil
		}
		nfID, err := toolutil.RequireString(req, "nf_id")
		if err != nil {
			return toolutil.InvalidArgument(err), nil
		}
		params := url.Values{}
		params.Set("nf-type", nfType)
		params.Set("nf-id", nfID)
		if v := req.GetString("tai", ""); v != "" {
			params.Set("tai", v)
		}
		if v := req.GetString("home_plmn_id", ""); v != "" {
			params.Set("home-plmn-id", v)
		}
		if v := req.GetString("slice_info_for_registration", ""); v != "" {
			params.Set("slice-info-request-for-registration", v)
		}
		if v := req.GetString("slice_info_for_pdu_session", ""); v != "" {
			params.Set("slice-info-request-for-pdu-session", v)
		}
		raw, apiErr := c.Get(ctx, nsselPrefix+"/network-slice-information", params)
		if apiErr != nil {
			return toolutil.Error(apiErr), nil
		}
		return mcp.NewToolResultText(string(raw)), nil
	}
}
