package command_test

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-exec"
)

// run returns the output of a command for the input lines "b" and "a".
func run(t *testing.T, program command.ExecCommand, options ...command.Option) ([]string, error) {
	t.Helper()
	in := gloo.SliceSource([][]byte{[]byte("b"), []byte("a")})
	var lines []string
	for item := range gloo.From(t.Context(), in, command.Exec(program, options...)).Chan() {
		if item.Error != nil {
			return lines, item.Error
		}
		lines = append(lines, string(item.Value))
	}
	return lines, nil
}

func TestExec(t *testing.T) {
	dir := t.TempDir()
	quoted := `it's "$HOME" * | x`
	script := func(text string) command.ExecCommand { return command.ExecCommand{"sh", "-c", text} }
	tests := []struct {
		name    string
		program command.ExecCommand
		options []command.Option
		want    []string
	}{
		{name: "the input goes to the program", program: command.ExecCommand{"sort"}, want: []string{"a", "b"}},
		{name: "R1 no shell", program: command.ExecCommand{"echo", quoted}, want: []string{quoted}},
		{
			name: "R1 a shell", program: command.ExecCommand{"sort", "| head -n 1; echo $((1 + 1))"},
			options: []command.Option{command.ExecUseShell}, want: []string{"a", "2"},
		},
		{
			name: "R1 the last shell counts", program: command.ExecCommand{"echo", "$HOME"},
			options: []command.Option{command.ExecShell("no-such-shell"), command.ExecNoShell}, want: []string{"$HOME"},
		},
		{
			name: "R2 directory", program: script(`printf '%s\n' "$PWD"`),
			options: []command.Option{command.ExecWorkingDir(dir)}, want: []string{dir},
		},
		{
			name: "R2 variables", program: script(`echo "$A $B $GLOO_KEPT"`),
			options: []command.Option{command.ExecEnvVar("A=1 '2'"), command.ExecEnvVar("B=x=y")},
			want:    []string{"1 '2' x=y kept"},
		},
		{
			name: "R4 the exit status is ignored", program: script("echo x; exit 3"),
			options: []command.Option{command.ExecIgnoreErrors}, want: []string{"x"},
		},
	}
	t.Setenv("GLOO_KEPT", "kept")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := run(t, tt.program, tt.options...); err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestExec_Errors(t *testing.T) {
	missing := command.ExecCommand{"definitely-not-a-real-command-xyz"}
	tests := []struct {
		want    error
		name    string
		text    string
		program command.ExecCommand
		options []command.Option
	}{
		{name: "R3 no command", want: command.ErrNoCommand},
		{
			name:    "R3 no sign",
			program: missing,
			options: []command.Option{command.ExecEnvVar("KEY")},
			want:    command.ErrVariable,
			text:    "KEY",
		},
		{
			name:    "R3 no key",
			program: missing,
			options: []command.Option{command.ExecEnvVar("=x")},
			want:    command.ErrVariable,
			text:    "=x",
		},
		{
			name:    "R4 no program",
			program: missing,
			options: []command.Option{command.ExecIgnoreErrors},
			want:    patterns.ErrSubprocessStart,
		},
		{
			name:    "R4 exit status",
			program: command.ExecCommand{"sh", "-c", "exit 3"},
			want:    patterns.ErrSubprocess,
			text:    "3",
		},
		{
			name: "R4 the last option counts", program: command.ExecCommand{"false"}, want: patterns.ErrSubprocess,
			options: []command.Option{command.ExecIgnoreErrors, command.ExecNoIgnoreErrors},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := run(t, tt.program, tt.options...)
			if got != nil || !errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.text) {
				t.Errorf("got %q, %v, want %v with %q", got, err, tt.want, tt.text)
			}
		})
	}
}

func TestExec_Quiet(t *testing.T) {
	file, err := os.Create(t.TempDir() + "/stderr")
	if err != nil {
		t.Fatal(err)
	}
	parent := os.Stderr
	os.Stderr = file
	t.Cleanup(func() { os.Stderr = parent; _ = file.Close() })
	tests := []struct {
		text    string
		options []command.Option
	}{
		{text: "default"},
		{text: "quiet", options: []command.Option{command.ExecQuiet}},
		{text: "last", options: []command.Option{command.ExecQuiet, command.ExecNoQuiet}},
	}
	for _, tt := range tests {
		if _, failure := run(t, command.ExecCommand{"sh", "-c", "echo " + tt.text + " >&2"}, tt.options...); failure != nil {
			t.Fatal(failure)
		}
	}
	got, err := os.ReadFile(file.Name())
	if err != nil || string(got) != "default\nlast\n" {
		t.Errorf("the error output is %q, %v", got, err)
	}
}
