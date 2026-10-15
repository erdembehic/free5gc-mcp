package amf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const oamPrefix = "/namf-oam/v1"

func registerOAM(s *server.MCPServer, c *sbi.Client) {
	addAmfUeList(s, c)
	addAmfUeGet(s, c)
}

func addAmfUeList(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("amf_ue_list",
			mcp.WithDescription(
				"Lists all UEs currently registered with this AMF. "+
					"Each entry includes SUPI, GUTI, Tracking Area Identity (MCC/MNC/TAC), "+
					"active PDU sessions (DNN, S-NSSAI, SM context reference), "+
					"and CM state (CONNECTED/IDLE). "+
					"Returns an empty list if no UEs are registered.",
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, err := c.Get(ctx, oamPrefix+"/registered-ue-context", nil)
			if err != nil {
				return toolutil.Error(err), nil
			}
			return mcp.NewToolResultText(withCount(raw)), nil
		},
	)
}

func addAmfUeGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("amf_ue_get",
			mcp.WithDescription(
				"Returns the AMF context for a specific UE identified by SUPI "+
					"(e.g. 'imsi-001010000000001'). "+
					"Includes GUTI, TAI, PDU sessions, and CM state.",
			),
			mcp.WithString("supi",
				mcp.Required(),
				mcp.Description("UE Subscription Permanent Identifier (e.g. imsi-001010000000001)."),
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
			raw, apiErr := c.Get(ctx, fmt.Sprintf("%s/registered-ue-context/%s", oamPrefix, url.PathEscape(supi)), nil)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(withCount(raw)), nil
		},
	)
}

// withCount wraps a JSON array response as {"ue_contexts": [...], "count": n}.
func withCount(raw json.RawMessage) string {
	var list []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &list) != nil {
		return string(raw)
	}
	out, err := json.Marshal(map[string]any{"ue_contexts": list, "count": len(list)})
	if err != nil {
		return string(raw)
	}
	return string(out)
}
