package alias_test

import (
	"testing"

	"github.com/gloo-foo/testable"

	exec "github.com/gloo-foo/cmd-exec/alias"
)

// The alias package gives the names of the command package without their
// prefix. A wrong name compiles, so the test checks the effect of each name.
func TestAlias(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name, want string
		program    exec.Command
		options    []exec.Option
		isFailed   bool
	}{
		{
			name:    "WorkingDir",
			program: exec.Command{"pwd"},
			options: []exec.Option{exec.WorkingDir(dir)},
			want:    dir + "\n",
		},
		{
			name:    "EnvVar",
			program: exec.Command{"sh", "-c", "echo $A"},
			options: []exec.Option{exec.EnvVar("A=1")},
			want:    "1\n",
		},
		{
			name:    "Shell",
			program: exec.Command{"echo", "$0"},
			options: []exec.Option{exec.Shell("/bin/sh")},
			want:    "/bin/sh\n",
		},
		{name: "UseShell", program: exec.Command{"echo", "$0"}, options: []exec.Option{exec.UseShell}, want: "sh\n"},
		{
			name:    "NoShell",
			program: exec.Command{"echo", "$0"},
			options: []exec.Option{exec.UseShell, exec.NoShell},
			want:    "$0\n",
		},
		{name: "IgnoreErrors", program: exec.Command{"false"}, options: []exec.Option{exec.IgnoreErrors}},
		{
			name: "NoIgnoreErrors", program: exec.Command{"false"},
			options: []exec.Option{exec.IgnoreErrors, exec.NoIgnoreErrors}, isFailed: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(exec.Exec(tt.program, tt.options...), "")
			if got != tt.want || (err != nil) != tt.isFailed {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
	if exec.Quiet == exec.NoQuiet || !bool(exec.Quiet) {
		t.Error("Quiet and NoQuiet are not the two values")
	}
}
