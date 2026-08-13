package main

import (
	"bytes"
	"fmt"
	"os/exec"
)

// ContainerBinary is the name of the apple/container CLI binary shelled out to.
const ContainerBinary = "container"

// BuildRunArgs assembles the argument list for `container run` from p, in the
// deterministic order the wizard collected them.
func BuildRunArgs(p RunParams) []string {
	args := []string{"run"}
	if p.Detach {
		args = append(args, "-d")
	}
	if p.Interactive {
		args = append(args, "-i")
	}
	if p.TTY {
		args = append(args, "-t")
	}
	for _, port := range p.Publish {
		args = append(args, "-p", port)
	}
	for _, vol := range p.Volumes {
		args = append(args, "-v", vol)
	}
	for _, env := range p.Env {
		args = append(args, "-e", env)
	}
	if p.Name != "" {
		args = append(args, "--name", p.Name)
	}
	if p.Memory != "" {
		args = append(args, "-m", p.Memory)
	}
	if p.CPUs != "" {
		args = append(args, "-c", p.CPUs)
	}
	if p.Remove {
		args = append(args, "--rm")
	}
	if p.Entrypoint != "" {
		args = append(args, "--entrypoint", p.Entrypoint)
	}
	if p.Workdir != "" {
		args = append(args, "-w", p.Workdir)
	}
	args = append(args, p.Image)
	args = append(args, p.Args...)
	return args
}

// BuildExecArgs assembles the argument list for `container exec` from p.
func BuildExecArgs(p ExecParams) []string {
	args := []string{"exec"}
	if p.Interactive {
		args = append(args, "-i")
	}
	if p.TTY {
		args = append(args, "-t")
	}
	for _, env := range p.Env {
		args = append(args, "-e", env)
	}
	if p.Workdir != "" {
		args = append(args, "-w", p.Workdir)
	}
	args = append(args, p.ContainerID)
	args = append(args, p.Args...)
	return args
}

// BuildStopArgs assembles the argument list for `container stop` from p.
func BuildStopArgs(p StopParams) []string {
	args := []string{"stop"}
	if p.All {
		args = append(args, "-a")
		return args
	}
	if p.Signal != "" {
		args = append(args, "-s", p.Signal)
	}
	if p.Time != "" {
		args = append(args, "-t", p.Time)
	}
	if p.ContainerID != "" {
		args = append(args, p.ContainerID)
	}
	return args
}

// BuildLogsArgs assembles the argument list for `container logs` from p.
func BuildLogsArgs(p LogsParams) []string {
	args := []string{"logs"}
	if p.Boot {
		args = append(args, "--boot")
	}
	if p.Follow {
		args = append(args, "-f")
	}
	if p.Tail != "" {
		args = append(args, "-n", p.Tail)
	}
	if p.ContainerID != "" {
		args = append(args, p.ContainerID)
	}
	return args
}

// BuildLsArgs assembles the argument list for `container ls` from p.
func BuildLsArgs(p LsParams) []string {
	args := []string{"ls"}
	if p.All {
		args = append(args, "-a")
	}
	if p.Quiet {
		args = append(args, "-q")
	}
	if p.Verbose {
		args = append(args, "-v")
	}
	return args
}

// ExecuteCommand runs name with args as a subprocess and returns its combined
// stdout. It is used for non-interactive commands (ls, stop, logs without
// -f, etc.); interactive commands go through the PTY handler instead.
func ExecuteCommand(name string, args []string) (string, error) {
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("%s %v: %w: %s", name, args, err, stderr.String())
	}
	return stdout.String(), nil
}
