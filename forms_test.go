package main

import "testing"

func TestSplitCSV_Empty(t *testing.T) {
	if got := splitCSV(""); got != nil {
		t.Errorf("splitCSV(\"\") = %v, want nil", got)
	}
	if got := splitCSV("   "); got != nil {
		t.Errorf("splitCSV(whitespace) = %v, want nil", got)
	}
}

func TestSplitCSV_Single(t *testing.T) {
	got := splitCSV("8080:80")
	assertArgsEqual(t, got, []string{"8080:80"})
}

func TestSplitCSV_MultipleWithSpaces(t *testing.T) {
	got := splitCSV("8080:80, 9090:90 ,  FOO=bar")
	assertArgsEqual(t, got, []string{"8080:80", "9090:90", "FOO=bar"})
}

func TestRunFormFields_ToRunParams(t *testing.T) {
	f := &runFormFields{
		image:      "nginx",
		detach:     true,
		publishCSV: "8080:80",
		volumesCSV: "/host:/data",
		envCSV:     "FOO=bar",
		name:       "web",
		memory:     "512m",
		cpus:       "2",
		remove:     true,
	}
	got := f.ToRunParams()
	if got.Image != "nginx" || !got.Detach || got.Name != "web" || got.Memory != "512m" ||
		got.CPUs != "2" || !got.Remove {
		t.Fatalf("ToRunParams() scalar fields = %+v", got)
	}
	assertArgsEqual(t, got.Publish, []string{"8080:80"})
	assertArgsEqual(t, got.Volumes, []string{"/host:/data"})
	assertArgsEqual(t, got.Env, []string{"FOO=bar"})
}

func TestExecFormFields_ToExecParams(t *testing.T) {
	f := &execFormFields{containerID: "web", interact: true, tty: true, shell: "/bin/sh"}
	got := f.ToExecParams()
	if got.ContainerID != "web" || !got.Interactive || !got.TTY {
		t.Fatalf("ToExecParams() = %+v", got)
	}
	assertArgsEqual(t, got.Args, []string{"/bin/sh"})
}

func TestExecFormFields_ToExecParams_NoShell(t *testing.T) {
	f := &execFormFields{containerID: "web"}
	got := f.ToExecParams()
	if len(got.Args) != 0 {
		t.Errorf("ToExecParams().Args = %v, want empty", got.Args)
	}
}

func TestStopFormFields_ToStopParams(t *testing.T) {
	f := &stopFormFields{containerID: "web", signal: "SIGTERM", timeout: "10"}
	got := f.ToStopParams()
	want := StopParams{ContainerID: "web", Signal: "SIGTERM", Time: "10"}
	if got != want {
		t.Errorf("ToStopParams() = %+v, want %+v", got, want)
	}
}

func TestLogsFormFields_ToLogsParams(t *testing.T) {
	f := &logsFormFields{containerID: "web", follow: true, tail: "50", boot: true}
	got := f.ToLogsParams()
	want := LogsParams{ContainerID: "web", Follow: true, Tail: "50", Boot: true}
	if got != want {
		t.Errorf("ToLogsParams() = %+v, want %+v", got, want)
	}
}

func TestLsFormFields_ToLsParams(t *testing.T) {
	f := &lsFormFields{all: true, quiet: true, verbose: true}
	got := f.ToLsParams()
	want := LsParams{All: true, Quiet: true, Verbose: true}
	if got != want {
		t.Errorf("ToLsParams() = %+v, want %+v", got, want)
	}
}

func TestErrRequired(t *testing.T) {
	err := errRequired("image")
	if err == nil || err.Error() != "image is required" {
		t.Errorf("errRequired(\"image\").Error() = %q, want %q", err.Error(), "image is required")
	}
}
