package ausf

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const authPrefix = "/nausf-auth/v1"

func registerUEAuth(s *server.MCPServer, c *sbi.Client) {
	addAusfUeAuthInitiate(s, c)
}

func addAusfUeAuthInitiate(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("ausf_ue_auth_initiate",
			mcp.WithDescription(
				"Initiates a 5G authentication procedure for a UE at the AUSF. "+
					"The AUSF fetches auth vectors from the UDM, selects 5G-AKA or EAP-AKA', "+
					"and returns an authentication context ID plus challenge data. "+
					"Side effect: the UDM generates a new authentication vector, which advances the "+
					"subscriber's SQN in the UDR. Returns UeAuthenticationCtx with authCtxId, authType, and links.",
			),
			mcp.WithString("supi_or_suci",
				mcp.Required(),
				mcp.Description(
					"UE identifier: SUPI (e.g. imsi-001010000000001) or SUCI "+
						"(concealed SUPI from registration request).",
				),
			),
			mcp.WithString("serving_network_name",
				mcp.Required(),
				mcp.Description(
					"Serving network name in 3GPP format, "+
						"e.g. \"5G:mnc001.mcc001.3gppnetwork.org\".",
				),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			supiOrSuci, err := toolutil.RequireString(req, "supi_or_suci")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			servingNetwork, err := toolutil.RequireString(req, "serving_network_name")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			body := map[string]any{
				"supiOrSuci":         supiOrSuci,
				"servingNetworkName": servingNetwork,
			}
			raw, apiErr := c.Post(ctx, fmt.Sprintf("%s/ue-authentications", authPrefix), body)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
