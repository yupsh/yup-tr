// Command yup-tr translates characters.
package main

import (
	"slices"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-tr"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `tr [OPTION]... SET1 [SET2]

Translate, squeeze, and/or delete characters from standard input,
writing to standard output.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "tr",
		Summary:  "translate or delete characters",
		Synopsis: synopsis,
		Build:    build,
		Least:    1,
		Most:     2,
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("delete", "d", "delete characters in SET1, do not translate", command.TrDelete),
			cli.Bool("squeeze-repeats", "s", "replace each repeated character with a single one", command.TrSqueeze),
			cli.Bool("complement", "c", "use the complement of SET1", command.TrComplement),
		},
	}
}

// build needs the second set if the program translates.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	sets := slices.Concat(inv.Operands, []string{""})
	if len(inv.Operands) == 1 && !inv.Has("delete") && !inv.Has("squeeze-repeats") {
		return nil, nil, cli.ErrMissingOperand
	}
	tr := command.Tr(command.TrSet(sets[0]), command.TrSet(sets[1]), inv.Options...)
	return cli.Lines(inv.Stdin), tr, nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
