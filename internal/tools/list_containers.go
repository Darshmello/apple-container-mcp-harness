package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Darshmello/apple-container-mcp-harness/internal/exec"
)

type ListContainersArgs struct {
	All bool `json:"all,omitempty" jsonschema:"include stopped containers, not just running ones"`
}

// RegisterListContainers registers the read-only list_containers tool. It
// never consults the approval gate.
func RegisterListContainers(server *mcp.Server, ex *exec.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_containers",
		Description: "List containers managed by Apple's container CLI (id, image, state). Read-only.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListContainersArgs) (*mcp.CallToolResult, any, error) {
		cliArgs := []string{"list", "--format", "json"}
		if args.All {
			cliArgs = append(cliArgs, "--all")
		}
		out, err := ex.Run(ctx, cliArgs...)
		if err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}, nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: out}}}, nil, nil
	})
}
