package main

import (
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"

	"os"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/vm"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: minicalc <file>")
		return 2
	}
	path := args[0]
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	compiled := compiler.Compile(build.DefaultSettings(), lean.ByteArrayFromBytes(source))
	if err := compiled.Error(); err.IsSome() {
		return report(path, err.UnwrapOr(build.Diagnostics{}))
	}
	executed := vm.Run(compiled.Value().UnwrapOr(ir.Program{}))
	if err := executed.Error(); err.IsSome() {
		return report(path, err.UnwrapOr(build.Diagnostics{}))
	}
	fmt.Println(executed.Value().UnwrapOr(0))
	return 0
}

func report(path string, err build.Diagnostics) int {
	lean.FoldList(err, struct{}{}, func(diagnostic build.Diagnostic, acc struct{}) struct{} {
		fmt.Fprintf(os.Stderr, "%s: %s: %s\n", path, diagnostic.Stage, diagnostic.Message)
		return acc
	})
	return 1
}
