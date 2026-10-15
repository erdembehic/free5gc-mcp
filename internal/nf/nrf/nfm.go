package nrf

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const nfmPrefix = "/nnrf-nfm/v1"

// nfTypeEnum mirrors the values in discovery.go
var nfTypeEnum = []string{
	"AMF", "SMF", "PCF", "AUSF", "UDM", "UDR",
	"NRF", "NSSF", "BSF", "CHF", "NEF", "UPF",
	"N3IWF", "TNGF", "SCP",
}

func registerNFM(s *server.MCPServer, c *sbi.Client) {
	addNrfNfInstancesList(s, c)
	addNrfNfInstanceGet(s, c)
	addNrfNfInstanceDeregister(s, c)
}

func addNrfNfInstancesList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nrf_nf_instances_list",
			mcp.WithDescription(
				"Lists NF instances registered in the NRF, optionally filtered by NF type. "+
					"Each entry is an NFProfile with nfInstanceId, nfStatus, IPv4 addresses, "+
					"NF service endpoints, capacity, and priority.",
			),
			mcp.WithString("nf_type",
				mcp.Description("NF type to list (e.g. AMF, SMF, PCF); all types when omitted."),
				mcp.Enum(nfTypeEnum...),
			),
			mcp.WithNumber("limit",
				mcp.Description("Maximum number of NF instances to return (default: 100)."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			params := url.Values{"limit": {strconv.Itoa(mcp.ParseInt(req, "limit", 100))}}
			if nfType := req.GetString("nf_type", ""); nfType != "" {
				params.Set("nf-type", nfType)
			}
			raw, apiErr := c.Get(ctx, nfmPrefix+"/nf-instances", params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNrfNfInstanceGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nrf_nf_instance_get",
			mcp.WithDescription(
				"Returns the NFProfile of a specific NF instance by its UUID. "+
					"Includes nfType, nfStatus, IPv4 addresses, NF services "+
					"(serviceInstanceId, serviceName, scheme, IP endpoints, versions), "+
					"capacity, priority, and heartbeat expiry time.",
			),
			mcp.WithString("nf_instance_id",
				mcp.Required(),
				mcp.Description("NF instance UUID (e.g. '00000000-0000-0000-0000-000000000001')."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "nf_instance_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/nf-instances/%s", nfmPrefix, url.PathEscape(id)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNrfNfInstanceDeregister(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nrf_nf_instance_deregister",
			mcp.WithDescription(
				"Deregisters an NF instance from the NRF. "+
					"This removes the NF profile and notifies any subscribers of the change. "+
					"The NF will no longer be discoverable. "+
					"Use with caution — the NF will need to re-register to rejoin the 5GC.",
			),
			mcp.WithString("nf_instance_id",
				mcp.Required(),
				mcp.Description("NF instance UUID to deregister."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "nf_instance_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Delete(ctx, fmt.Sprintf("%s/nf-instances/%s", nfmPrefix, url.PathEscape(id)))
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
