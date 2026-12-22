//go:build !gosettagen

package main

import (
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
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: sap1-compiler <file>")
		return 2
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	result := compiler.Compile(source)
	if !result.IsOk() {
		diagnostics := result.Error().UnwrapOr(build.Diagnostics{})
		lean.FoldList(diagnostics, errOut, func(d build.Diagnostic, out io.Writer) io.Writer {
			if d.Span.IsSome() {
				span := d.Span.UnwrapOr(build.SourceSpan{})
				fmt.Fprintf(out, "%s:%d: %s: %s\n", args[0], span.Start, d.Stage, d.Message)
			} else {
				fmt.Fprintf(out, "%s: %s: %s\n", args[0], d.Stage, d.Message)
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
