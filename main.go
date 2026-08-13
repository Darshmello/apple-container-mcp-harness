package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
)

func main() {
	fmt.Println("Core-CLI — natural language wizard for apple/container")
	fmt.Println("What do you want to do? (e.g. \"run nginx\", \"list containers\", \"stop my-web\")")

	var input string
	if err := huh.NewInput().
		Title("Command").
		Placeholder("run / exec / stop / logs / ls").
		Value(&input).
		Run(); err != nil {
		fail(err)
	}

	f := NewFSM()
	cmd := DetectIntent(input)
	if cmd == CommandUnknown {
		cmd = promptForCommand()
	}
	if err := f.SelectCommand(cmd); err != nil {
		fail(err)
	}

	args, interactive, err := collectAndBuild(f)
	if err != nil {
		fail(err)
	}

	if err := f.ConfirmForm(); err != nil {
		fail(err)
	}
	if err := f.StartExecuting(); err != nil {
		fail(err)
	}

	if interactive {
		err = RunInteractive(ContainerBinary, args)
	} else {
		var out string
		out, err = ExecuteCommand(ContainerBinary, args)
		if out != "" {
			fmt.Print(out)
		}
	}
	f.FinishExecuting()

	if err != nil {
		fail(err)
	}
}

// promptForCommand asks the user to pick explicitly when natural-language
// intent detection can't determine a command.
func promptForCommand() Command {
	options := []huh.Option[Command]{
		huh.NewOption("run — start a container", CommandRun),
		huh.NewOption("exec — attach to a running container", CommandExec),
		huh.NewOption("stop — stop a container", CommandStop),
		huh.NewOption("logs — tail container logs", CommandLogs),
		huh.NewOption("ls — list containers", CommandLs),
	}
	var selected Command
	if err := huh.NewSelect[Command]().
		Title("Which command?").
		Options(options...).
		Value(&selected).
		Run(); err != nil {
		fail(err)
	}
	return selected
}

// collectAndBuild runs the form for f.Command, converts it to the matching
// *Params struct, and builds the final `container` CLI argument list.
// It returns whether the resulting command needs a PTY (interactive shells).
func collectAndBuild(f *FSM) (args []string, interactive bool, err error) {
	switch f.Command {
	case CommandRun:
		fields := &runFormFields{}
		if err = NewRunForm(fields).Run(); err != nil {
			return nil, false, err
		}
		p := fields.ToRunParams()
		f.Params.Run = p
		return BuildRunArgs(p), p.Interactive && p.TTY, nil

	case CommandExec:
		fields := &execFormFields{}
		if err = NewExecForm(fields).Run(); err != nil {
			return nil, false, err
		}
		p := fields.ToExecParams()
		f.Params.Exec = p
		return BuildExecArgs(p), p.Interactive && p.TTY, nil

	case CommandStop:
		fields := &stopFormFields{}
		if err = NewStopForm(fields).Run(); err != nil {
			return nil, false, err
		}
		p := fields.ToStopParams()
		f.Params.Stop = p
		return BuildStopArgs(p), false, nil

	case CommandLogs:
		fields := &logsFormFields{}
		if err = NewLogsForm(fields).Run(); err != nil {
			return nil, false, err
		}
		p := fields.ToLogsParams()
		f.Params.Logs = p
		return BuildLogsArgs(p), false, nil

	case CommandLs:
		fields := &lsFormFields{}
		if err = NewLsForm(fields).Run(); err != nil {
			return nil, false, err
		}
		p := fields.ToLsParams()
		f.Params.Ls = p
		return BuildLsArgs(p), false, nil

	default:
		return nil, false, fmt.Errorf("unhandled command: %v", f.Command)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	if strings.Contains(err.Error(), "executable file not found") {
		fmt.Fprintln(os.Stderr, "hint: is the `container` CLI installed? See https://github.com/apple/container")
	}
	os.Exit(1)
}
