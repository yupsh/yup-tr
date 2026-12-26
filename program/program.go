// Package program describes the program yup-tr, which translates characters.
package program

import (
	"slices"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-tr"
)

const synopsis = `tr [OPTION]... SET1 [SET2]

Translate, squeeze, and/or delete characters from standard input,
writing to standard output.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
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
	return inv.Stdin, tr, nil
}
