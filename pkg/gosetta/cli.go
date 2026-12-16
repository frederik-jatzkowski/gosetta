package gosetta

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// RunCLI runs a generator's composed stages. Args exclude the executable name.
// The exit code is 1 for generation errors and 2 for invalid arguments.
func (composer *Composer) RunCLI(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("generation", flag.ContinueOnError)
	flags.SetOutput(stderr)
	through := flags.String("through", "", "generate up to and including this stage")
	flags.Usage = func() {
		fmt.Fprintln(stdout, "Usage: generator [-through stage]")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "generation: unexpected argument %q\n", flags.Arg(0))
		return 2
	}
	if err := composer.Generate(*through); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
