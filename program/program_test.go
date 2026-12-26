package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-tr/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), nil, []clitest.Case{
		{Args: []string{"a", "b"}, Stdin: stdin, Stdout: "b\nb\n"},
		{Args: []string{"-d", "a"}, Stdin: stdin, Stdout: "b\n\n"},
		{Args: []string{"-s", "a"}, Stdin: stdin, Stdout: "b\na\n"},
		{Args: []string{"-c", "a-zn", "."}, Stdin: stdin, Stdout: "b.a.\n"},
		{Args: []string{"a"}, Stdin: stdin, Stderr: "missing operand", Status: 1},
		{Stdin: stdin, Stderr: "missing operand", Status: 1},
	})
}
