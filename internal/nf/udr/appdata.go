package udr

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

func registerAppData(s *server.MCPServer, c *sbi.Client) {
	addUdrPfdsList(s, c)
	addUdrPfdGet(s, c)
	addUdrInfluenceDataList(s, c)
}

func addUdrPfdsList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_pfds_list",
			mcp.WithDescription(
				"Returns all Packet Flow Descriptions (PFDs) stored in the UDR. "+
					"PFDs describe application traffic patterns (IP tuples, URLs, domain names) "+
					"used by SMF/UPF to classify traffic for policy enforcement. "+
					"Optionally filter by application IDs.",
			),
			mcp.WithString("app_ids",
				mcp.Description("Comma-separated application IDs to filter (optional)."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			params := url.Values{}
			for _, id := range strings.Split(req.GetString("app_ids", ""), ",") {
				if id = strings.TrimSpace(id); id != "" {
					params.Add("appId", id)
				}
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/application-data/pfds", drPrefix), params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrPfdGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_pfd_get",
			mcp.WithDescription(
				"Returns Packet Flow Descriptions (PFDs) for a specific application from the UDR. "+
					"Includes the PFD set with flow descriptions (IP/port tuples, domain names, URLs) "+
					"used to classify this application's traffic.",
			),
			mcp.WithString("app_id",
				mcp.Required(),
				mcp.Description("Application ID (e.g. \"app1\")."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appID, err := toolutil.RequireString(req, "app_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/application-data/pfds/%s", drPrefix, url.PathEscape(appID)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addUdrInfluenceDataList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("udr_influence_data_list",
			mcp.WithDescription(
				"Returns Traffic Influence data stored in the UDR. "+
					"Lists AF-registered traffic steering rules with their "+
					"DNAI, routing profile, temporal/spatial validity conditions, "+
					"and target UE/DNN/S-NSSAI filters. "+
					"Used by SMF to steer traffic to specific Data Network Access Identifiers.",
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/application-data/influenceData", drPrefix), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
