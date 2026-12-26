// Package alias provides unprefixed names for exec command flags.
//
//	import exec "github.com/gloo-foo/cmd-exec/alias"
//	exec.Exec(exec.Command{"ls", "-la"}, exec.WorkingDir("/tmp"))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-exec"
)

// Option is one setting of [Exec].
type Option = command.Option

// Exec runs a program; see the command package.
func Exec(program Command, options ...Option) gloo.Command[[]byte, []byte] {
	return command.Exec(program, options...)
}

type (
	// Command is a program and its arguments.
	Command = command.ExecCommand
	// WorkingDir is the directory the program runs in.
	WorkingDir = command.ExecWorkingDir
	// EnvVar is one variable for the program, as "KEY=value".
	EnvVar = command.ExecEnvVar
	// Shell is the shell that reads the command as a line of shell text.
	Shell = command.ExecShell
)

const (
	// UseShell reads the command with sh.
	UseShell = command.ExecUseShell
	// NoShell runs the program itself.
	NoShell = command.ExecNoShell
	// Quiet leaves out the error output of the program.
	Quiet = command.ExecQuiet
	// NoQuiet passes the error output to the one of this process.
	NoQuiet = command.ExecNoQuiet
	// IgnoreErrors makes each exit status of the program a success.
	IgnoreErrors = command.ExecIgnoreErrors
	// NoIgnoreErrors makes an exit status other than 0 an error.
	NoIgnoreErrors = command.ExecNoIgnoreErrors
)
