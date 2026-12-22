//go:build !gosettagen

package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/assembly"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/compiler"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("sap1-compiler", flag.ContinueOnError)
	flags.SetOutput(errOut)
	flags.Usage = func() {
		fmt.Fprintln(errOut, "usage: sap1-compiler [-O level] <file>")
		flags.PrintDefaults()
	}
	level := flags.Uint("O", 0, "optimization level (0, 1, or 2)")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *level > 2 {
		fmt.Fprintf(errOut, "invalid optimization level %d\n", *level)
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	path := flags.Arg(0)
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	result := compiler.Compile(build.Settings{OptimizationLevel: *level}, source)
	if !result.IsOk() {
		diagnostics := result.Error().UnwrapOr(build.Diagnostics{})
		lean.FoldList(diagnostics, errOut, func(d build.Diagnostic, out io.Writer) io.Writer {
			if d.Span.IsSome() {
				span := d.Span.UnwrapOr(build.SourceSpan{})
				fmt.Fprintf(out, "%s:%d: %s: %s\n", path, span.Start, d.Stage, d.Message)
			} else {
				fmt.Fprintf(out, "%s: %s: %s\n", path, d.Stage, d.Message)
			}
			return out
		})
		return 1
	}
	if err := assembly.Write(out, result.Value().UnwrapOr(machine.Program{})); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
