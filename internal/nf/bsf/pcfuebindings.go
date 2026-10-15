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

func registerPCFUEBindings(s *server.MCPServer, c *sbi.Client) {
	addBsfPcfUeBindingsList(s, c)
	addBsfPcfUeBindingDelete(s, c)
}

func addBsfPcfUeBindingsList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("bsf_pcf_ue_bindings_list",
			mcp.WithDescription(
				"Queries PCF UE-level policy bindings stored in the BSF. "+
					"Returns the PCF instance serving AM/UE policy for the given UE, "+
					"identified by SUPI or GPSI. "+
					"Use to find which PCF holds the AM policy association for a UE.",
			),
			mcp.WithString("supi",
				mcp.Description("UE SUPI filter (e.g. \"imsi-001010000000001\"). Optional."),
			),
			mcp.WithString("gpsi",
				mcp.Description("UE GPSI filter (e.g. \"msisdn-0900000000\"). Optional."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			params := url.Values{}
			if v := req.GetString("supi", ""); v != "" {
				params.Set("supi", v)
			}
			if v := req.GetString("gpsi", ""); v != "" {
				params.Set("gpsi", v)
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/pcf-ue-bindings", bsfPrefix), params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addBsfPcfUeBindingDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("bsf_pcf_ue_binding_delete",
			mcp.WithDescription(
				"Deletes a PCF UE-level policy binding from the BSF. "+
					"Removes the record associating a UE's AM policy with its serving PCF. "+
					"Called when the PCF deregisters or the UE deregisters from the network.",
			),
			mcp.WithString("binding_id",
				mcp.Required(),
				mcp.Description("PCF UE binding ID to delete."),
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
			raw, apiErr := c.Delete(ctx, fmt.Sprintf("%s/pcf-ue-bindings/%s", bsfPrefix, url.PathEscape(id)))
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
