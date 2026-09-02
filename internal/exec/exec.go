// Package exec provides a single, validated entry point for shelling out to
// the `container` CLI. All tool implementations route through Executor
// instead of calling os/exec directly, so input validation and the
// mutating-operation approval gate live in one place.
package exec

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

var containerIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// ValidateContainerID rejects empty IDs, IDs that would be parsed as a CLI
// flag (leading "-"), and anything outside the character set `container`
// itself accepts for container names/IDs.
func ValidateContainerID(id string) error {
	if id == "" {
		return fmt.Errorf("container_id must not be empty")
	}
	if !containerIDPattern.MatchString(id) {
		return fmt.Errorf("invalid container_id %q: must match %s", id, containerIDPattern.String())
	}
	return nil
}

// Executor runs the `container` CLI as a subprocess (never via a shell, so
// there is no shell-metacharacter injection surface) and centralizes the
// approval gate for mutating operations.
type Executor struct {
	// AutoApprove disables the approval gate on mutating operations
	// (currently just exec_into). Set via the server's --auto-approve
	// flag. Read-only tools ignore this entirely.
	AutoApprove bool
}

func NewExecutor(autoApprove bool) *Executor {
	return &Executor{AutoApprove: autoApprove}
}

// RequireApproval returns an error identifying op if the executor was not
// started with --auto-approve. This is the entire confirm-gate: a
// server-startup-time flag, not a per-call MCP elicitation round-trip.
func (e *Executor) RequireApproval(op string) error {
	if e.AutoApprove {
		return nil
	}
	return fmt.Errorf(
		"%s requires approval: this server was started without --auto-approve. "+
			"Restart it with --auto-approve if you want to allow this operation", op,
	)
}

// Run executes `container <args...>` and returns combined stdout+stderr.
func (e *Executor) Run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "container", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("container %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
