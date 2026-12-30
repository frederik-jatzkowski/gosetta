package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/vm"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("minicalc", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprintln(os.Stderr, "usage: minicalc [--optimization N | -O N] [--no-dead-code] <file>") }
	settings := build.DefaultSettings()
	flags.UintVar(&settings.OptimizationLevel, "optimization", settings.OptimizationLevel, "optimization level")
	flags.UintVar(&settings.OptimizationLevel, "O", settings.OptimizationLevel, "optimization level")
	noDeadCode := flags.Bool("no-dead-code", false, "cap the optimization level at 1")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	if *noDeadCode && settings.ShouldEliminateDeadCode() {
		settings.OptimizationLevel = 1
	}
	path := flags.Arg(0)
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	compiled := compiler.Compile(settings, lean.ByteArrayFromBytes(source))
	if err := compiled.Error(); err.IsSome() {
		return report(path, source, err.UnwrapOr(build.Diagnostics{}))
	}
	executed := vm.Run(compiled.Value().UnwrapOr(ir.Program{}))
	if err := executed.Error(); err.IsSome() {
		return report(path, source, err.UnwrapOr(build.Diagnostics{}))
	}
	fmt.Println(executed.Value().UnwrapOr(0))
	return 0
}

func report(path string, source []byte, err build.Diagnostics) int {
	lean.FoldList(err, struct{}{}, func(diagnostic build.Diagnostic, acc struct{}) struct{} {
		location := path
		if diagnostic.Span.IsSome() {
			line, column := position(source, diagnostic.Span.UnwrapOr(build.SourceSpan{}).Start)
			location = fmt.Sprintf("%s:%d:%d", path, line, column)
		}
		fmt.Fprintf(os.Stderr, "%s: %s: %s\n", location, diagnostic.Stage, diagnostic.Message)
		return acc
	})
	return 1
}

// position converts a byte offset to a line and column. Columns count bytes.
func position(source []byte, offset uint) (line, column int) {
	before := source[:min(offset, uint(len(source)))]
	return bytes.Count(before, []byte("\n")) + 1, len(before) - bytes.LastIndexByte(before, '\n')
}
