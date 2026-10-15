package bsf

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const bsfPrefix = "/nbsf-management/v1"

func registerPCFBindings(s *server.MCPServer, c *sbi.Client) {
	addBsfPcfBindingsList(s, c)
	addBsfPcfBindingGet(s, c)
	addBsfPcfBindingDelete(s, c)
}

func addBsfPcfBindingsList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("bsf_pcf_bindings_list",
			mcp.WithDescription(
				"Queries PCF session bindings stored in the BSF. "+
					"Returns the PCF instance ID and address that is serving "+
					"the PDU session identified by the given IP address, SUPI, "+
					"GPSI, DNN, or S-NSSAI. "+
					"Use to find which PCF is responsible for a given session — "+
					"exactly one of ipv4_addr, ipv6_prefix, or mac_addr48 is required per 3GPP TS 29.521.",
			),
			mcp.WithString("ipv4_addr",
				mcp.Description("UE IPv4 address (e.g. \"10.60.0.1\"). Mutually exclusive with ipv6_prefix and mac_addr48."),
			),
			mcp.WithString("ipv6_prefix",
				mcp.Description("UE IPv6 prefix (e.g. \"2001:db8::/32\"). Mutually exclusive with ipv4_addr and mac_addr48."),
			),
			mcp.WithString("mac_addr48",
				mcp.Description("UE MAC address (e.g. \"00:11:22:33:44:55\"). Mutually exclusive with ipv4_addr and ipv6_prefix."),
			),
			mcp.WithString("dnn",
				mcp.Description("Data Network Name filter (e.g. \"internet\"). Optional."),
			),
			mcp.WithString("supi",
				mcp.Description("UE SUPI filter (e.g. \"imsi-001010000000001\"). Optional."),
			),
			mcp.WithString("gpsi",
				mcp.Description("UE GPSI filter (e.g. \"msisdn-0900000000\"). Optional."),
			),
			mcp.WithString("snssai",
				mcp.Description("S-NSSAI filter as JSON (e.g. {\"sst\":1,\"sd\":\"010203\"}). Optional."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		bsfPcfBindingsListHandler(c),
	)
}

func bsfPcfBindingsListHandler(c *sbi.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := url.Values{}
		if v := req.GetString("ipv4_addr", ""); v != "" {
			params.Set("ipv4Addr", v)
		}
		if v := req.GetString("ipv6_prefix", ""); v != "" {
			params.Set("ipv6Prefix", v)
		}
		if v := req.GetString("mac_addr48", ""); v != "" {
			params.Set("macAddr48", v)
		}
		if v := req.GetString("dnn", ""); v != "" {
			params.Set("dnn", v)
		}
		if v := req.GetString("supi", ""); v != "" {
			params.Set("supi", v)
		}
		if v := req.GetString("gpsi", ""); v != "" {
			params.Set("gpsi", v)
		}
		if v := req.GetString("snssai", ""); v != "" {
			params.Set("snssai", v)
		}
		raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/pcfBindings", bsfPrefix), params)
		if apiErr != nil {
			return toolutil.Error(apiErr), nil
		}
		return mcp.NewToolResultText(string(raw)), nil
	}
}

func addBsfPcfBindingGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("bsf_pcf_binding_get",
			mcp.WithDescription(
				"Returns a specific PCF session binding by its binding ID. "+
					"Includes the PCF instance ID, PCF address, UE IP, DNN, S-NSSAI, "+
					"and SUPI/GPSI of the bound session.",
			),
			mcp.WithString("binding_id",
				mcp.Required(),
				mcp.Description("PCF binding ID assigned at binding creation."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "binding_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/pcfBindings/%s", bsfPrefix, url.PathEscape(id)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addBsfPcfBindingDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("bsf_pcf_binding_delete",
			mcp.WithDescription(
				"Deletes a PCF session binding from the BSF. "+
					"Removes the association between the PDU session IP address "+
					"and the serving PCF. Called by the SMF/PCF when a PDU session terminates.",
			),
			mcp.WithString("binding_id",
				mcp.Required(),
				mcp.Description("PCF binding ID to delete."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := toolutil.RequireString(req, "binding_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Delete(ctx, fmt.Sprintf("%s/pcfBindings/%s", bsfPrefix, url.PathEscape(id)))
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
