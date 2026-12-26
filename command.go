// Package command provides exec, which runs a program as a part of a pipeline.
package command

import (
	"slices"
	"strings"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

const (
	// ErrNoCommand reports a command without a program.
	ErrNoCommand gloo.Error = "exec: no command"
	// ErrVariable reports an ExecEnvVar that is not "KEY=value".
	ErrVariable gloo.Error = "exec: invalid variable"
)

// ExecCommand is a program and its arguments.
type ExecCommand []string

// Exec runs a program. The input of Exec is the standard input of the program,
// and the standard output of the program is the output of Exec.
//
//   - R1: The program gets each argument as it is. No shell reads it, unless
//     there is an ExecShell. Then the shell reads the words of the command, with
//     spaces between them, as one line.
//   - R2: The program runs in ExecWorkingDir, with the variables of this process
//     and each ExecEnvVar.
//   - R3: An empty command fails with ErrNoCommand, and an ExecEnvVar without a
//     key or without "=" fails with ErrVariable. Then no program runs.
//   - R4: A program that does not start fails with
//     [patterns.ErrSubprocessStart]. An exit status other than 0 fails with
//     [patterns.ErrSubprocess], unless there is ExecIgnoreErrors.
func Exec(command ExecCommand, options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	if len(command) == 0 {
		return patterns.Fail[[]byte](ErrNoCommand)
	}
	if i := slices.IndexFunc(s.variables, isInvalid); i >= 0 {
		return patterns.Fail[[]byte](ErrVariable.With(nil, "variable", s.variables[i]))
	}
	argv := s.argv(command)
	return patterns.Subprocess(patterns.Process{
		Name:          patterns.ProcessName(argv[0]),
		Args:          patterns.Strings[patterns.ProcessArg](argv[1:]),
		Dir:           string(s.workingDir),
		Env:           patterns.Strings[string](s.variables),
		Stderr:        s.stderr,
		IsExitIgnored: bool(s.isExitIgnored),
	})
}

// argv returns the program to run with its arguments.
func (s Settings) argv(command ExecCommand) ExecCommand {
	if s.shell == ExecNoShell {
		return command
	}
	return ExecCommand{string(s.shell), "-c", strings.Join(command, " ")}
}

// isInvalid reports whether a variable has no key or no "=".
func isInvalid(variable ExecEnvVar) bool { return strings.Index(string(variable), "=") < 1 }
