// Command server is the apple-container-mcp-harness MCP server, exposing
// three Apple `container` CLI operations as tools: list_containers,
// container_logs (both read-only), and exec_into (mutating, gated behind
// --auto-approve).
package main

import (
	"context"
	"flag"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Darshmello/apple-container-mcp-harness/internal/exec"
	"github.com/Darshmello/apple-container-mcp-harness/internal/tools"
)

func main() {
	autoApprove := flag.Bool("auto-approve", false, "allow exec_into to run without manual confirmation (used by the eval harness; leave unset for Claude Desktop)")
	flag.Parse()

	ex := exec.NewExecutor(*autoApprove)

	server := mcp.NewServer(&mcp.Implementation{Name: "apple-container-mcp-harness"}, nil)
	tools.RegisterListContainers(server, ex)
	tools.RegisterContainerLogs(server, ex)
	tools.RegisterExecInto(server, ex)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}
