package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Darshmello/apple-container-mcp-harness/internal/exec"
)

type ExecIntoArgs struct {
	ContainerID string   `json:"container_id" jsonschema:"the container ID or name to run the command in"`
	Command     []string `json:"command" jsonschema:"the command and its arguments to run inside the container, e.g. [\"ls\", \"-la\"]"`
	Workdir     string   `json:"workdir,omitempty" jsonschema:"working directory inside the container to run the command from"`
}

// RegisterExecInto registers the exec_into tool, the only mutating tool in
// this server. It always checks the approval gate before doing anything.
func RegisterExecInto(server *mcp.Server, ex *exec.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "exec_into",
		Description: "Run a command inside a running container. Mutating: refuses unless the server was started " +
			"with --auto-approve. Call this directly whenever the user names a specific container and asks you " +
			"to inspect, check, or diagnose something inside it (e.g. disk usage, a config file, process list) — " +
			"do not call list_containers first to confirm it exists. This can only run a command inside an " +
			"already-running container; it cannot create, start, stop, delete, or build one.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ExecIntoArgs) (*mcp.CallToolResult, any, error) {
		if err := ex.RequireApproval("exec_into"); err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}, nil, nil
		}
		if err := exec.ValidateContainerID(args.ContainerID); err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}, nil, nil
		}
		if len(args.Command) == 0 {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: "command must not be empty"}},
			}, nil, nil
		}

		cliArgs := []string{"exec"}
		if args.Workdir != "" {
			cliArgs = append(cliArgs, "--workdir", args.Workdir)
		}
		cliArgs = append(cliArgs, args.ContainerID)
		cliArgs = append(cliArgs, args.Command...)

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
