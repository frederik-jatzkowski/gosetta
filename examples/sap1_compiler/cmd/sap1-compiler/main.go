//go:build !gosettagen

package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/sap1"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	level := sap1.O0
	report := len(args) == 2
	if report {
		switch args[0] {
		case "-O0":
		case "-O1":
			level = sap1.O1
		case "-O2":
			level = sap1.O2
		default:
			return usage(errOut)
		}
		args = args[1:]
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-O") {
		return usage(errOut)
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	result := compiler.CompileAtLevel(source, level)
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
	program := result.Value().UnwrapOr(sap1.Program{})
	if err := program.WriteAssembly(out); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if report {
		code, data := program.Size()
		fmt.Fprintf(errOut, "%d instruction bytes, %d data bytes, %d total bytes (fits in 16 bytes: %t)\n",
			code, data, code+data, code+data <= 16)
	}
	return 0
}

func usage(errOut io.Writer) int {
	fmt.Fprintln(errOut, "usage: sap1-compiler [-O0|-O1|-O2] <file>")
	return 2
}
