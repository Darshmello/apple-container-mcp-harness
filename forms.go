package main

import (
	"strings"

	"github.com/charmbracelet/huh"
)

// splitCSV parses a comma-separated user input string (e.g. "8080:80, 9090:90")
// into a trimmed, non-empty slice. Returns nil for blank input.
func splitCSV(input string) []string {
	if strings.TrimSpace(input) == "" {
		return nil
	}
	parts := strings.Split(input, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// runFormFields backs the huh.Form for `container run`. Fields are bound
// directly to RunParams via pointers, so form completion == params filled.
type runFormFields struct {
	image      string
	detach     bool
	interact   bool
	tty        bool
	publishCSV string
	volumesCSV string
	envCSV     string
	name       string
	memory     string
	cpus       string
	remove     bool
}

// NewRunForm builds the interactive form that collects RunParams.
func NewRunForm(f *runFormFields) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Image").Placeholder("nginx:latest").Value(&f.image).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errRequired("image")
					}
					return nil
				}),
			huh.NewConfirm().Title("Run in background (detached)?").Value(&f.detach),
			huh.NewConfirm().Title("Interactive (-i)?").Value(&f.interact),
			huh.NewConfirm().Title("Allocate a TTY (-t)?").Value(&f.tty),
		),
		huh.NewGroup(
			huh.NewInput().Title("Ports to publish").Placeholder("8080:80, 9090:90 (optional)").Value(&f.publishCSV),
			huh.NewInput().Title("Volumes to mount").Placeholder("/host:/container (optional)").Value(&f.volumesCSV),
			huh.NewInput().Title("Environment variables").Placeholder("KEY=value, KEY2=value2 (optional)").Value(&f.envCSV),
		),
		huh.NewGroup(
			huh.NewInput().Title("Container name").Placeholder("optional").Value(&f.name),
			huh.NewInput().Title("Memory limit").Placeholder("512m (optional)").Value(&f.memory),
			huh.NewInput().Title("CPU limit").Placeholder("2 (optional)").Value(&f.cpus),
			huh.NewConfirm().Title("Remove on exit (--rm)?").Value(&f.remove),
		),
	)
}

// ToRunParams converts completed form fields into a RunParams struct.
func (f *runFormFields) ToRunParams() RunParams {
	return RunParams{
		Image:       f.image,
		Detach:      f.detach,
		Interactive: f.interact,
		TTY:         f.tty,
		Publish:     splitCSV(f.publishCSV),
		Volumes:     splitCSV(f.volumesCSV),
		Env:         splitCSV(f.envCSV),
		Name:        f.name,
		Memory:      f.memory,
		CPUs:        f.cpus,
		Remove:      f.remove,
	}
}

type execFormFields struct {
	containerID string
	interact    bool
	tty         bool
	shell       string
}

// NewExecForm builds the interactive form that collects ExecParams.
func NewExecForm(f *execFormFields) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Container ID or name").Value(&f.containerID).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errRequired("container ID")
					}
					return nil
				}),
			huh.NewInput().Title("Shell / command").Placeholder("/bin/sh").Value(&f.shell),
			huh.NewConfirm().Title("Interactive (-i)?").Value(&f.interact),
			huh.NewConfirm().Title("Allocate a TTY (-t)?").Value(&f.tty),
		),
	)
}

func (f *execFormFields) ToExecParams() ExecParams {
	args := []string{}
	if strings.TrimSpace(f.shell) != "" {
		args = append(args, f.shell)
	}
	return ExecParams{
		ContainerID: f.containerID,
		Interactive: f.interact,
		TTY:         f.tty,
		Args:        args,
	}
}

type stopFormFields struct {
	containerID string
	all         bool
	signal      string
	timeout     string
}

// NewStopForm builds the interactive form that collects StopParams.
func NewStopForm(f *stopFormFields) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().Title("Stop all containers?").Value(&f.all),
			huh.NewInput().Title("Container ID or name").Value(&f.containerID).
				Validate(func(s string) error {
					if !f.all && strings.TrimSpace(s) == "" {
						return errRequired("container ID")
					}
					return nil
				}),
			huh.NewInput().Title("Signal").Placeholder("SIGTERM (optional)").Value(&f.signal),
			huh.NewInput().Title("Timeout seconds").Placeholder("optional").Value(&f.timeout),
		),
	)
}

func (f *stopFormFields) ToStopParams() StopParams {
	return StopParams{
		ContainerID: f.containerID,
		All:         f.all,
		Signal:      f.signal,
		Time:        f.timeout,
	}
}

type logsFormFields struct {
	containerID string
	follow      bool
	tail        string
	boot        bool
}

// NewLogsForm builds the interactive form that collects LogsParams.
func NewLogsForm(f *logsFormFields) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Container ID or name").Value(&f.containerID).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errRequired("container ID")
					}
					return nil
				}),
			huh.NewConfirm().Title("Follow (tail -f)?").Value(&f.follow),
			huh.NewInput().Title("Tail lines").Placeholder("optional").Value(&f.tail),
			huh.NewConfirm().Title("Show boot output?").Value(&f.boot),
		),
	)
}

func (f *logsFormFields) ToLogsParams() LogsParams {
	return LogsParams{
		ContainerID: f.containerID,
		Follow:      f.follow,
		Tail:        f.tail,
		Boot:        f.boot,
	}
}

type lsFormFields struct {
	all     bool
	quiet   bool
	verbose bool
}

// NewLsForm builds the interactive form that collects LsParams.
func NewLsForm(f *lsFormFields) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().Title("Show all (including stopped)?").Value(&f.all),
			huh.NewConfirm().Title("Quiet (IDs only)?").Value(&f.quiet),
			huh.NewConfirm().Title("Verbose?").Value(&f.verbose),
		),
	)
}

func (f *lsFormFields) ToLsParams() LsParams {
	return LsParams{All: f.all, Quiet: f.quiet, Verbose: f.verbose}
}

type requiredFieldError struct{ field string }

func (e requiredFieldError) Error() string { return e.field + " is required" }

func errRequired(field string) error { return requiredFieldError{field: field} }
