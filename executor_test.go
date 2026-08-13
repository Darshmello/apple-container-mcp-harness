package main

import (
	"strings"
	"testing"
)

func TestBuildRunArgs_Minimal(t *testing.T) {
	p := RunParams{Image: "nginx"}
	got := BuildRunArgs(p)
	want := []string{"run", "nginx"}
	assertArgsEqual(t, got, want)
}

func TestBuildRunArgs_FullOptions(t *testing.T) {
	p := RunParams{
		Image:       "nginx",
		Detach:      true,
		Interactive: true,
		TTY:         true,
		Publish:     []string{"8080:80"},
		Volumes:     []string{"/host:/data"},
		Env:         []string{"FOO=bar"},
		Name:        "my-web",
		Memory:      "512m",
		CPUs:        "2",
		Remove:      true,
		Entrypoint:  "/bin/sh",
		Workdir:     "/app",
		Args:        []string{"-c", "echo hi"},
	}
	got := BuildRunArgs(p)
	want := []string{
		"run",
		"-d",
		"-i",
		"-t",
		"-p", "8080:80",
		"-v", "/host:/data",
		"-e", "FOO=bar",
		"--name", "my-web",
		"-m", "512m",
		"-c", "2",
		"--rm",
		"--entrypoint", "/bin/sh",
		"-w", "/app",
		"nginx",
		"-c", "echo hi",
	}
	assertArgsEqual(t, got, want)
}

func TestBuildRunArgs_MultipleVolumesAndPorts(t *testing.T) {
	p := RunParams{
		Image:   "redis",
		Publish: []string{"6379:6379", "6380:6380"},
		Volumes: []string{"/a:/a", "/b:/b"},
	}
	got := BuildRunArgs(p)
	want := []string{
		"run",
		"-p", "6379:6379",
		"-p", "6380:6380",
		"-v", "/a:/a",
		"-v", "/b:/b",
		"redis",
	}
	assertArgsEqual(t, got, want)
}

func TestBuildExecArgs(t *testing.T) {
	p := ExecParams{
		ContainerID: "my-web",
		Interactive: true,
		TTY:         true,
		Env:         []string{"FOO=bar"},
		Workdir:     "/app",
		Args:        []string{"/bin/sh"},
	}
	got := BuildExecArgs(p)
	want := []string{
		"exec",
		"-i",
		"-t",
		"-e", "FOO=bar",
		"-w", "/app",
		"my-web",
		"/bin/sh",
	}
	assertArgsEqual(t, got, want)
}

func TestBuildExecArgs_Minimal(t *testing.T) {
	p := ExecParams{ContainerID: "my-web", Args: []string{"ls"}}
	got := BuildExecArgs(p)
	want := []string{"exec", "my-web", "ls"}
	assertArgsEqual(t, got, want)
}

func TestBuildStopArgs(t *testing.T) {
	p := StopParams{ContainerID: "my-web", Signal: "SIGTERM", Time: "10"}
	got := BuildStopArgs(p)
	want := []string{"stop", "-s", "SIGTERM", "-t", "10", "my-web"}
	assertArgsEqual(t, got, want)
}

func TestBuildStopArgs_All(t *testing.T) {
	p := StopParams{All: true}
	got := BuildStopArgs(p)
	want := []string{"stop", "-a"}
	assertArgsEqual(t, got, want)
}

func TestBuildLogsArgs(t *testing.T) {
	p := LogsParams{ContainerID: "my-web", Follow: true, Tail: "50", Boot: true}
	got := BuildLogsArgs(p)
	want := []string{"logs", "--boot", "-f", "-n", "50", "my-web"}
	assertArgsEqual(t, got, want)
}

func TestBuildLogsArgs_Minimal(t *testing.T) {
	p := LogsParams{ContainerID: "my-web"}
	got := BuildLogsArgs(p)
	want := []string{"logs", "my-web"}
	assertArgsEqual(t, got, want)
}

func TestBuildLsArgs(t *testing.T) {
	p := LsParams{All: true, Quiet: true, Verbose: true}
	got := BuildLsArgs(p)
	want := []string{"ls", "-a", "-q", "-v"}
	assertArgsEqual(t, got, want)
}

func TestBuildLsArgs_Empty(t *testing.T) {
	got := BuildLsArgs(LsParams{})
	want := []string{"ls"}
	assertArgsEqual(t, got, want)
}

func TestExecuteCommand_Success(t *testing.T) {
	out, err := ExecuteCommand("echo", []string{"hello"})
	if err != nil {
		t.Fatalf("ExecuteCommand returned error: %v", err)
	}
	if strings.TrimSpace(out) != "hello" {
		t.Errorf("ExecuteCommand output = %q, want %q", out, "hello")
	}
}

func TestExecuteCommand_NonZeroExit(t *testing.T) {
	_, err := ExecuteCommand("false", nil)
	if err == nil {
		t.Error("ExecuteCommand with failing command expected error, got nil")
	}
}

func TestExecuteCommand_BinaryNotFound(t *testing.T) {
	_, err := ExecuteCommand("this-binary-does-not-exist-xyz", nil)
	if err == nil {
		t.Error("ExecuteCommand with missing binary expected error, got nil")
	}
}

func assertArgsEqual(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("args = %v, want %v", got, want)
		}
	}
}
