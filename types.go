package main

// Command identifies which apple/container subcommand the wizard is building.
type Command int

const (
	CommandUnknown Command = iota
	CommandRun
	CommandExec
	CommandStop
	CommandLogs
	CommandLs
)

func (c Command) String() string {
	switch c {
	case CommandRun:
		return "run"
	case CommandExec:
		return "exec"
	case CommandStop:
		return "stop"
	case CommandLogs:
		return "logs"
	case CommandLs:
		return "ls"
	default:
		return "unknown"
	}
}

// State identifies a step in the wizard's FSM.
type State int

const (
	StateMainMenu State = iota
	StateRunForm
	StateExecForm
	StateStopForm
	StateLogsForm
	StateLsForm
	StateConfirm
	StateExecuting
	StateDone
)

// RunParams collects the parameters needed to build a `container run` command.
type RunParams struct {
	Image       string
	Detach      bool
	Interactive bool
	TTY         bool
	Publish     []string // "8080:80"
	Volumes     []string // "/host:/container"
	Env         []string // "KEY=value"
	Name        string
	Memory      string // "512m"
	CPUs        string // "2"
	Remove      bool   // --rm
	Entrypoint  string
	Workdir     string
	Args        []string
}

// ExecParams collects the parameters needed to build a `container exec` command.
type ExecParams struct {
	ContainerID string
	Interactive bool
	TTY         bool
	Env         []string
	Workdir     string
	Args        []string
}

// StopParams collects the parameters needed to build a `container stop` command.
type StopParams struct {
	ContainerID string
	All         bool
	Signal      string
	Time        string
}

// LogsParams collects the parameters needed to build a `container logs` command.
type LogsParams struct {
	ContainerID string
	Follow      bool
	Tail        string
	Boot        bool
}

// LsParams collects the parameters needed to build a `container ls` command.
type LsParams struct {
	All     bool
	Quiet   bool
	Verbose bool
}

// WizardParams is the union of all per-command params gathered during the wizard.
type WizardParams struct {
	Run  RunParams
	Exec ExecParams
	Stop StopParams
	Logs LogsParams
	Ls   LsParams
}
