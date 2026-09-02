package tools

import (
	"context"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Darshmello/apple-container-mcp-harness/internal/exec"
)

type ContainerLogsArgs struct {
	ContainerID string `json:"container_id" jsonschema:"the container ID or name to fetch logs from"`
	Tail        int    `json:"tail,omitempty" jsonschema:"number of lines to show from the end of the logs; omit for all logs"`
	Boot        bool   `json:"boot,omitempty" jsonschema:"show the boot log instead of the process's stdio log"`
}

// RegisterContainerLogs registers the read-only container_logs tool. It
// never consults the approval gate.
func RegisterContainerLogs(server *mcp.Server, ex *exec.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "container_logs",
		Description: "Fetch logs from a container by ID or name. Read-only. Call this directly whenever the " +
			"user names a specific container and wants to see its output, errors, or why it's behaving a " +
			"certain way — do not call list_containers first to confirm the container exists; if the ID is " +
			"wrong, the error message will say so.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ContainerLogsArgs) (*mcp.CallToolResult, any, error) {
		if err := exec.ValidateContainerID(args.ContainerID); err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}, nil, nil
		}

		cliArgs := []string{"logs"}
		if args.Boot {
			cliArgs = append(cliArgs, "--boot")
		}
		if args.Tail > 0 {
			cliArgs = append(cliArgs, "-n", strconv.Itoa(args.Tail))
		}
		cliArgs = append(cliArgs, args.ContainerID)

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
