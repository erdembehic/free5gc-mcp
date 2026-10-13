package smf

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const upiPrefix = "/upi/v1"

func registerUPI(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("smf_up_nodes_links_list",
			mcp.WithDescription(
				"Returns the current user plane topology as seen by the SMF: "+
					"all UPF nodes (AN, UPF, PSA) and the N9 links between them. "+
					"Each node entry includes node ID, node type, and supported "+
					"interface types. Each link entry includes the two node IDs "+
					"it connects and the associated DNAI. "+
					"Reflects the live UPF graph after any dynamic additions.",
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, err := c.Get(ctx, upiPrefix+"/upNodesLinks", nil)
			if err != nil {
				return toolutil.Error(err), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
