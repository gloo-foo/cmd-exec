package exec_test

import (
	"os"

	gloo "github.com/gloo-foo/framework"

	exec "github.com/gloo-foo/cmd-exec/alias"
)

// words is the lines that the examples pass to a program.
var words = [][]byte{[]byte("hello"), []byte("world")}

func ExampleExec() {
	// printf 'hello\nworld\n' | tr a-z A-Z
	upper := exec.Exec(exec.Command{"tr", "a-z", "A-Z"})
	if _, err := gloo.Run(gloo.SliceSource(words), gloo.ByteWriteTo(os.Stdout), upper); err != nil {
		panic(err)
	}
	// Output:
	// HELLO
	// WORLD
}

func ExampleExec_shell() {
	// printf 'hello\nworld\n' | sh -c 'sort -r | head -n 1'
	last := exec.Exec(exec.Command{"sort -r | head -n 1"}, exec.UseShell)
	if _, err := gloo.Run(gloo.SliceSource(words), gloo.ByteWriteTo(os.Stdout), last); err != nil {
		panic(err)
	}
	// Output:
	// world
}
