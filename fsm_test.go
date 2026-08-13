package main

import "testing"

func TestDetectIntent_Run(t *testing.T) {
	cases := []string{
		"run",
		"run an image",
		"start a container",
		"spin up nginx",
		"deploy my app",
		"launch redis",
	}
	for _, in := range cases {
		if got := DetectIntent(in); got != CommandRun {
			t.Errorf("DetectIntent(%q) = %v, want CommandRun", in, got)
		}
	}
}

func TestDetectIntent_Exec(t *testing.T) {
	cases := []string{
		"exec",
		"exec into my-container",
		"attach to the container",
		"shell into web-server",
		"open a shell",
	}
	for _, in := range cases {
		if got := DetectIntent(in); got != CommandExec {
			t.Errorf("DetectIntent(%q) = %v, want CommandExec", in, got)
		}
	}
}

func TestDetectIntent_Stop(t *testing.T) {
	cases := []string{
		"stop",
		"stop my-container",
		"kill the container",
		"halt everything",
		"shut down web-server",
	}
	for _, in := range cases {
		if got := DetectIntent(in); got != CommandStop {
			t.Errorf("DetectIntent(%q) = %v, want CommandStop", in, got)
		}
	}
}

func TestDetectIntent_Logs(t *testing.T) {
	cases := []string{
		"logs",
		"show logs for web-server",
		"tail the logs",
		"follow logs",
	}
	for _, in := range cases {
		if got := DetectIntent(in); got != CommandLogs {
			t.Errorf("DetectIntent(%q) = %v, want CommandLogs", in, got)
		}
	}
}

func TestDetectIntent_Ls(t *testing.T) {
	cases := []string{
		"ls",
		"list containers",
		"show running containers",
		"what's running",
	}
	for _, in := range cases {
		if got := DetectIntent(in); got != CommandLs {
			t.Errorf("DetectIntent(%q) = %v, want CommandLs", in, got)
		}
	}
}

func TestDetectIntent_Unknown(t *testing.T) {
	cases := []string{"", "banana", "hello there", "asdkjasd"}
	for _, in := range cases {
		if got := DetectIntent(in); got != CommandUnknown {
			t.Errorf("DetectIntent(%q) = %v, want CommandUnknown", in, got)
		}
	}
}

func TestNewFSM_InitialState(t *testing.T) {
	f := NewFSM()
	if f.State != StateMainMenu {
		t.Errorf("NewFSM().State = %v, want StateMainMenu", f.State)
	}
	if f.Command != CommandUnknown {
		t.Errorf("NewFSM().Command = %v, want CommandUnknown", f.Command)
	}
}

func TestFSM_SelectCommand_TransitionsToCorrectForm(t *testing.T) {
	cases := []struct {
		cmd   Command
		state State
	}{
		{CommandRun, StateRunForm},
		{CommandExec, StateExecForm},
		{CommandStop, StateStopForm},
		{CommandLogs, StateLogsForm},
		{CommandLs, StateLsForm},
	}
	for _, c := range cases {
		f := NewFSM()
		if err := f.SelectCommand(c.cmd); err != nil {
			t.Fatalf("SelectCommand(%v) returned error: %v", c.cmd, err)
		}
		if f.State != c.state {
			t.Errorf("SelectCommand(%v): State = %v, want %v", c.cmd, f.State, c.state)
		}
		if f.Command != c.cmd {
			t.Errorf("SelectCommand(%v): Command = %v, want %v", c.cmd, f.Command, c.cmd)
		}
	}
}

func TestFSM_SelectCommand_UnknownIsRejected(t *testing.T) {
	f := NewFSM()
	if err := f.SelectCommand(CommandUnknown); err == nil {
		t.Error("SelectCommand(CommandUnknown) expected error, got nil")
	}
	if f.State != StateMainMenu {
		t.Errorf("State after rejected SelectCommand = %v, want StateMainMenu (unchanged)", f.State)
	}
}

func TestFSM_SelectCommand_OnlyValidFromMainMenu(t *testing.T) {
	f := NewFSM()
	if err := f.SelectCommand(CommandRun); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Already past main menu; selecting again should fail.
	if err := f.SelectCommand(CommandExec); err == nil {
		t.Error("SelectCommand from non-main-menu state expected error, got nil")
	}
}

func TestFSM_ConfirmForm_TransitionsToConfirm(t *testing.T) {
	f := NewFSM()
	_ = f.SelectCommand(CommandRun)
	if err := f.ConfirmForm(); err != nil {
		t.Fatalf("ConfirmForm() returned error: %v", err)
	}
	if f.State != StateConfirm {
		t.Errorf("State = %v, want StateConfirm", f.State)
	}
}

func TestFSM_ConfirmForm_InvalidFromMainMenu(t *testing.T) {
	f := NewFSM()
	if err := f.ConfirmForm(); err == nil {
		t.Error("ConfirmForm() from StateMainMenu expected error, got nil")
	}
}

func TestFSM_Execute_TransitionsToExecutingThenDone(t *testing.T) {
	f := NewFSM()
	_ = f.SelectCommand(CommandLs)
	_ = f.ConfirmForm()
	if err := f.StartExecuting(); err != nil {
		t.Fatalf("StartExecuting() returned error: %v", err)
	}
	if f.State != StateExecuting {
		t.Errorf("State = %v, want StateExecuting", f.State)
	}
	f.FinishExecuting()
	if f.State != StateDone {
		t.Errorf("State = %v, want StateDone", f.State)
	}
}

func TestFSM_StartExecuting_InvalidWithoutConfirm(t *testing.T) {
	f := NewFSM()
	_ = f.SelectCommand(CommandLs)
	if err := f.StartExecuting(); err == nil {
		t.Error("StartExecuting() without ConfirmForm expected error, got nil")
	}
}

func TestFSM_Reset_ReturnsToMainMenu(t *testing.T) {
	f := NewFSM()
	_ = f.SelectCommand(CommandRun)
	_ = f.ConfirmForm()
	f.Reset()
	if f.State != StateMainMenu {
		t.Errorf("State after Reset = %v, want StateMainMenu", f.State)
	}
	if f.Command != CommandUnknown {
		t.Errorf("Command after Reset = %v, want CommandUnknown", f.Command)
	}
}
