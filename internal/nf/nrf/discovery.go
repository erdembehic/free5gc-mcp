package nrf

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const discPrefix = "/nnrf-disc/v1"

// NF type values per 3GPP TS 29.510
var nfTypes = []string{
	"AMF", "SMF", "PCF", "AUSF", "UDM", "UDR",
	"NRF", "NSSF", "BSF", "CHF", "NEF", "UPF",
	"N3IWF", "TNGF", "SCP",
}

func registerDiscovery(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nrf_nf_discover",
			mcp.WithDescription(
				"Discovers NF instances registered in the NRF matching the given criteria. "+
					"target_nf_type and requester_nf_type are required by the NRF. "+
					"Returns a SearchResult with nfInstances array and validityPeriod. "+
					"Use this to find active endpoints for a specific NF type.",
			),
			mcp.WithString("target_nf_type",
				mcp.Required(),
				mcp.Description("NF type to discover (e.g. AMF, SMF, PCF, UDM, AUSF, UDR, NSSF, BSF, CHF, NEF, UPF)."),
				mcp.Enum(nfTypes...),
			),
			mcp.WithString("requester_nf_type",
				mcp.Required(),
				mcp.Description("NF type of the requester (identifies caller, e.g. SMF, AMF)."),
				mcp.Enum(nfTypes...),
			),
			mcp.WithString("supi",
				mcp.Description("Filter by UE SUPI (e.g. imsi-001010000000001, optional)."),
			),
			mcp.WithString("snssais",
				mcp.Description("Filter by S-NSSAI as JSON (e.g. [{\"sst\":1,\"sd\":\"010203\"}], optional)."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			targetType, err := toolutil.RequireString(req, "target_nf_type")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			requesterType, err := toolutil.RequireString(req, "requester_nf_type")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}

			params := url.Values{
				"target-nf-type":    {targetType},
				"requester-nf-type": {requesterType},
			}
			if supi := req.GetString("supi", ""); supi != "" {
				params.Set("supi", supi)
			}
			if snssais := req.GetString("snssais", ""); snssais != "" {
				params.Set("snssais", snssais)
			}

			raw, apiErr := c.Get(ctx, discPrefix+"/nf-instances", params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
