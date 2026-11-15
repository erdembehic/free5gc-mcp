package amf

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
	"github.com/erdembehic/free5gc-mcp/internal/toolutil"
)

const commPrefix = "/namf-comm/v1"

func registerComm(s *server.MCPServer, c *sbi.Client) {
	addAmfN1n2MessageStatusGet(s, c)
	addAmfUeContextRelease(s, c)
}

func addAmfN1n2MessageStatusGet(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("amf_n1n2_message_status_get",
			mcp.WithDescription(
				"Returns the delivery status of an N1N2 message transfer previously requested by another NF "+
					"(e.g. the SMF). Status values: N1_N2_TRANSFER_INITIATED, N1_MSG_NOT_TRANSFERRED, "+
					"UE_NOT_RESPONDING, N2_MSG_NOT_TRANSFERRED. "+
					"Use the n1n2MessageId from the Location header of that transfer.",
			),
			mcp.WithString("ue_context_id",
				mcp.Required(),
				mcp.Description("UE context identifier (SUPI, GUTI, or ueContextId)."),
			),
			mcp.WithString("n1n2_message_id",
				mcp.Required(),
				mcp.Description("N1N2 message ID as returned by the transfer operation."),
			),
			mcp.WithTitleAnnotation("View"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ueCtxID, err := toolutil.RequireString(req, "ue_context_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			msgID, err := toolutil.RequireString(req, "n1n2_message_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			raw, apiErr := c.Get(ctx,
				fmt.Sprintf("%s/ue-contexts/%s/n1-n2-messages/%s", commPrefix, url.PathEscape(ueCtxID), url.PathEscape(msgID)),
				nil,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}

func addAmfUeContextRelease(s *server.MCPServer, c *sbi.Client) {
	s.AddTool(
		mcp.NewTool("amf_ue_context_release",
			mcp.WithDescription(
				"Namf_Communication UEContextRelease (TS 29.518): deletes the UE context held by this AMF, "+
					"as done by the old AMF after an inter-AMF mobility procedure. "+
					"The UE context is removed from the AMF without NAS signaling to the UE; "+
					"use only to clean up stale contexts. "+
					"body must contain ngapCause, e.g. {\"ngapCause\":{\"group\":0,\"value\":0}}.",
			),
			mcp.WithString("ue_context_id",
				mcp.Required(),
				mcp.Description("UE context identifier: SUPI (imsi-...) or 5g-guti-...."),
			),
			mcp.WithObject("body",
				mcp.Required(),
				mcp.Description("UEContextRelease (TS 29.518 §6.1.6.2.11) with the mandatory ngapCause field."),
			),
			mcp.WithTitleAnnotation("Execute"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ueCtxID, err := toolutil.RequireString(req, "ue_context_id")
			if err != nil {
				return toolutil.InvalidArgument(err), nil
			}
			bodyArg, ok := req.GetArguments()["body"]
			if !ok || bodyArg == nil {
				return toolutil.InvalidArgument(errors.New("required argument \"body\" not found")), nil
			}
			raw, apiErr := c.Post(ctx,
				fmt.Sprintf("%s/ue-contexts/%s/release", commPrefix, url.PathEscape(ueCtxID)),
				bodyArg,
			)
			if apiErr != nil {
				return toolutil.Error(apiErr), nil
			}
			return mcp.NewToolResultText(string(raw)), nil
		},
	)
}
