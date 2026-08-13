package main

import (
	"fmt"
	"strings"
)

// intentSpec defines the lexicon a single Command is recognized by.
// words are matched as whole tokens (so "run" doesn't match "running");
// phrases are matched as raw substrings for short, fixed multi-word idioms.
type intentSpec struct {
	command Command
	words   map[string]struct{}
	phrases []string
}

var intentSpecs = []intentSpec{
	{
		command: CommandRun,
		words:   toWordSet("run", "start", "deploy", "launch"),
		phrases: []string{"spin up"},
	},
	{
		command: CommandExec,
		words:   toWordSet("exec", "attach", "shell"),
	},
	{
		command: CommandStop,
		words:   toWordSet("stop", "kill", "halt"),
		phrases: []string{"shut down"},
	},
	{
		command: CommandLogs,
		words:   toWordSet("logs", "log", "tail"),
	},
	{
		command: CommandLs,
		words:   toWordSet("ls", "list", "running"),
	},
}

func toWordSet(words ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(words))
	for _, w := range words {
		set[w] = struct{}{}
	}
	return set
}

// tokenize lowercases input and splits it into alphanumeric words, discarding
// punctuation (so "my-container" -> ["my", "container"], "what's" -> ["what", "s"]).
func tokenize(input string) []string {
	lower := strings.ToLower(input)
	return strings.FieldsFunc(lower, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
}

// DetectIntent maps free-form natural language input to a deterministic
// Command using prefix-tree-style word matching. Returns CommandUnknown if
// no keyword or phrase in the input is recognized.
func DetectIntent(input string) Command {
	lower := strings.ToLower(input)
	words := tokenize(input)

	for _, spec := range intentSpecs {
		for _, w := range words {
			if _, ok := spec.words[w]; ok {
				return spec.command
			}
		}
		for _, phrase := range spec.phrases {
			if strings.Contains(lower, phrase) {
				return spec.command
			}
		}
	}
	return CommandUnknown
}

// FSM drives the wizard through its states: pick a command, fill its form,
// confirm, execute, done. Transitions are deterministic and reject invalid
// moves rather than silently ignoring them.
type FSM struct {
	State   State
	Command Command
	Params  WizardParams
}

// NewFSM returns an FSM positioned at the main menu with no command selected.
func NewFSM() *FSM {
	return &FSM{
		State:   StateMainMenu,
		Command: CommandUnknown,
	}
}

var commandToState = map[Command]State{
	CommandRun:  StateRunForm,
	CommandExec: StateExecForm,
	CommandStop: StateStopForm,
	CommandLogs: StateLogsForm,
	CommandLs:   StateLsForm,
}

// SelectCommand moves the FSM from the main menu into the form state for cmd.
// It fails if cmd is unrecognized or the FSM isn't currently at the main menu.
func (f *FSM) SelectCommand(cmd Command) error {
	if f.State != StateMainMenu {
		return fmt.Errorf("cannot select command from state %v: must be at main menu", f.State)
	}
	state, ok := commandToState[cmd]
	if !ok {
		return fmt.Errorf("cannot select unknown command")
	}
	f.Command = cmd
	f.State = state
	return nil
}

// ConfirmForm moves the FSM from a command's form state to the confirmation
// state. It fails if the FSM isn't currently in a form state.
func (f *FSM) ConfirmForm() error {
	if _, ok := commandToState[f.Command]; !ok || f.State != commandToState[f.Command] {
		return fmt.Errorf("cannot confirm form from state %v: no form in progress", f.State)
	}
	f.State = StateConfirm
	return nil
}

// StartExecuting moves the FSM from the confirmation state to executing.
// It fails if the FSM hasn't been confirmed yet.
func (f *FSM) StartExecuting() error {
	if f.State != StateConfirm {
		return fmt.Errorf("cannot start executing from state %v: must confirm first", f.State)
	}
	f.State = StateExecuting
	return nil
}

// FinishExecuting moves the FSM from executing to done.
func (f *FSM) FinishExecuting() {
	f.State = StateDone
}

// Reset returns the FSM to its initial state, discarding the selected
// command and any collected parameters.
func (f *FSM) Reset() {
	f.State = StateMainMenu
	f.Command = CommandUnknown
	f.Params = WizardParams{}
}
