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
					"Used by SMF to steer traffic to specific Data Network Access Identifiers. "+
					"free5gc returns an empty list unless at least one filter is given; "+
					"records created for any UE (interGroupId AnyUE) match every supis or "+
					"internal_group_ids filter.",
			),
			mcp.WithString("dnns",
				mcp.Description("Comma-separated DNNs, e.g. \"internet\"."),
			),
			mcp.WithString("snssais",
				mcp.Description("S-NSSAIs as a JSON array, e.g. [{\"sst\":1,\"sd\":\"010203\"}]."),
			),
			mcp.WithString("supis",
				mcp.Description("Comma-separated SUPIs, e.g. \"imsi-208930000000001\"."),
			),
			mcp.WithString("internal_group_ids",
				mcp.Description("Comma-separated internal group identifiers (takes precedence over supis)."),
			),
			mcp.WithString("influence_ids",
				mcp.Description("Comma-separated influence data identifiers."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			params := url.Values{}
			for arg, query := range map[string]string{
				"dnns":               "dnns",
				"snssais":            "snssais",
				"supis":              "supis",
				"internal_group_ids": "internal-Group-Id",
				"influence_ids":      "influence-Ids",
			} {
				if v := strings.TrimSpace(req.GetString(arg, "")); v != "" {
					params.Set(query, v)
				}
			}
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/application-data/influenceData", drPrefix), params)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
