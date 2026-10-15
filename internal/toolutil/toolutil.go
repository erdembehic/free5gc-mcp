// Package toolutil builds the JSON error payloads returned by every MCP tool.
package toolutil

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// Error converts a failed SBI call (or any other error) into an MCP error result.
func Error(err error) *mcp.CallToolResult {
	payload := map[string]any{"error": true, "code": "TOOL_ERROR", "detail": err.Error()}
	var apiErr *sbi.APIError
	if errors.As(err, &apiErr) {
		payload = map[string]any{
			"error":    true,
			"code":     apiErr.NF + "_API_ERROR",
			"status":   apiErr.StatusCode,
			"detail":   apiErr.Detail,
			"endpoint": apiErr.Endpoint,
			"method":   apiErr.Method,
		}
	}
	return mcp.NewToolResultError(marshal(payload))
}

// RequireString returns a required string argument and rejects empty or blank values.
// An empty identifier would otherwise turn "/resource/{id}" into the collection URL
// "/resource/", so a GET or DELETE would hit a different SBI resource.
func RequireString(req mcp.CallToolRequest, name string) (string, error) {
	v, err := req.RequireString(name)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(v) == "" {
		return "", fmt.Errorf("argument %q must not be empty", name)
	}
	return v, nil
}

// InvalidArgument reports a missing or malformed tool argument.
func InvalidArgument(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(marshal(map[string]any{
		"error":  true,
		"code":   "INVALID_ARGUMENT",
		"detail": err.Error(),
	}))
}

func marshal(payload map[string]any) string {
	b, err := json.Marshal(payload)
	if err != nil {
		return `{"error":true,"code":"TOOL_ERROR"}`
	}
	return string(b)
}
