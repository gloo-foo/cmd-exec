package command

import (
	"io"
	"slices"

	gloo "github.com/gloo-foo/framework"
)

// Option is one setting of [Exec].
type Option = gloo.Option[Settings]

type (
	// ExecWorkingDir is the directory the program runs in.
	ExecWorkingDir string
	// ExecEnvVar is one variable for the program, as "KEY=value". Each use adds
	// a variable. The program gets the variables of this process too.
	ExecEnvVar string
	// ExecShell is the shell that reads the command as a line of shell text. The
	// words of the command are not quoted, so they can hold pipes, patterns and
	// variables. Do not put text from an unknown source in such a command.
	ExecShell string

	execQuiet            bool
	execIgnoreExitStatus bool
)

const (
	// ExecUseShell reads the command with sh.
	ExecUseShell ExecShell = "sh"
	// ExecNoShell runs the program itself. It is the default.
	ExecNoShell ExecShell = ""

	// ExecQuiet leaves out the error output of the program.
	ExecQuiet execQuiet = true
	// ExecNoQuiet passes the error output to the one of this process. It is the
	// default.
	ExecNoQuiet execQuiet = false

	// ExecIgnoreErrors makes each exit status of the program a success.
	ExecIgnoreErrors execIgnoreExitStatus = true
	// ExecNoIgnoreErrors makes an exit status other than 0 an error. It is the
	// default.
	ExecNoIgnoreErrors execIgnoreExitStatus = false
)

// Settings is what the options of one [Exec] call select.
type Settings struct {
	stderr        io.Writer
	workingDir    ExecWorkingDir
	shell         ExecShell
	variables     []ExecEnvVar
	isExitIgnored execIgnoreExitStatus
}

// Configure returns the settings with v in effect.
func (v ExecWorkingDir) Configure(s Settings) Settings { s.workingDir = v; return s }

// Configure returns the settings with v in effect.
func (v ExecEnvVar) Configure(s Settings) Settings {
	s.variables = slices.Concat(s.variables, []ExecEnvVar{v})
	return s
}

// Configure returns the settings with v in effect.
func (v ExecShell) Configure(s Settings) Settings { s.shell = v; return s }

// Configure returns the settings with v in effect.
func (v execQuiet) Configure(s Settings) Settings {
	s.stderr = nil
	if v {
		s.stderr = io.Discard
	}
	return s
}

// Configure returns the settings with v in effect.
func (v execIgnoreExitStatus) Configure(s Settings) Settings { s.isExitIgnored = v; return s }
