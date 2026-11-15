package nef

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

// pfdMngPrefix is the AF/SCS-facing PFD management service.
const pfdMngPrefix = "/3gpp-pfd-management/v1"

// nefPfdPrefix is the NEF-internal PFD store (nnef-pfdmanagement).
const nefPfdPrefix = "/nnef-pfdmanagement/v1"

func registerPFD(s *server.MCPServer, c *sbi.Client) {
	addNefPfdApplicationsList(s, c)
	addNefPfdApplicationGet(s, c)
	addNefPfdTransactionsList(s, c)
	addNefPfdTransactionGet(s, c)
	addNefPfdTransactionDelete(s, c)
}

func addNefPfdApplicationsList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_pfd_applications_list",
			mcp.WithDescription(
				"Lists all PFD (Packet Flow Description) applications stored in the NEF. "+
					"Returns application IDs with their PFD sets containing flow descriptions "+
					"(IP 5-tuples, domain names, URLs) used by the SMF/UPF for traffic classification. "+
					"This queries the NEF-internal PFD store (nnef-pfdmanagement/v1).",
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/applications", nefPfdPrefix), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNefPfdApplicationGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_pfd_application_get",
			mcp.WithDescription(
				"Returns PFD sets for a specific application from the NEF PFD store. "+
					"Each PFD set contains flow descriptions (IP tuples, domain names, URLs) "+
					"that identify this application's traffic. "+
					"Queries the NEF-internal PFD store (nnef-pfdmanagement/v1).",
			),
			mcp.WithString("app_id",
				mcp.Required(),
				mcp.Description("Application ID (e.g. \"youtube\", \"netflix\")."),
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
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/applications/%s", nefPfdPrefix, url.PathEscape(appID)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNefPfdTransactionsList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_pfd_transactions_list",
			mcp.WithDescription(
				"Lists all PFD management transactions for an SCS/AS from the NEF. "+
					"Each transaction groups one or more application PFD sets submitted by the SCS/AS. "+
					"Queries the AF/SCS-facing service (3gpp-pfd-management/v1).",
			),
			mcp.WithString("scs_as_id",
				mcp.Required(),
				mcp.Description("SCS/AS identifier that submitted the PFD transactions."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			scsAsID, err := toolutil.RequireString(req, "scs_as_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/%s/transactions", pfdMngPrefix, url.PathEscape(scsAsID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNefPfdTransactionGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_pfd_transaction_get",
			mcp.WithDescription(
				"Returns a specific PFD management transaction for an SCS/AS. "+
					"Includes all application PFD sets submitted in this transaction. "+
					"Queries the AF/SCS-facing service (3gpp-pfd-management/v1).",
			),
			mcp.WithString("scs_as_id",
				mcp.Required(),
				mcp.Description("SCS/AS identifier."),
			),
			mcp.WithString("trans_id",
				mcp.Required(),
				mcp.Description("Transaction ID."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			scsAsID, err := toolutil.RequireString(req, "scs_as_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			transID, err := toolutil.RequireString(req, "trans_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/%s/transactions/%s", pfdMngPrefix, url.PathEscape(scsAsID), url.PathEscape(transID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addNefPfdTransactionDelete(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("nef_pfd_transaction_delete",
			mcp.WithDescription(
				"Deletes a PFD management transaction and all its application PFD sets from the NEF. "+
					"The NEF will propagate the deletion to the UDR, "+
					"removing the corresponding PFDs from the SMF/UPF traffic classification tables.",
			),
			mcp.WithString("scs_as_id",
				mcp.Required(),
				mcp.Description("SCS/AS identifier."),
			),
			mcp.WithString("trans_id",
				mcp.Required(),
				mcp.Description("Transaction ID to delete."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			scsAsID, err := toolutil.RequireString(req, "scs_as_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			transID, err := toolutil.RequireString(req, "trans_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Delete(ctx,
				fmt.Sprintf("%s/%s/transactions/%s", pfdMngPrefix, url.PathEscape(scsAsID), url.PathEscape(transID)),
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
