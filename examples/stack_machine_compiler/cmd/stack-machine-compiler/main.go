package main

import (
	"bytes"
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"

	"os"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/vm"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: stack-machine-compiler <expression>")
		return 2
	}
	compiled := compiler.Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte(args[0])))
	if err := compiled.Error(); err.IsSome() {
		return report(args[0], err.UnwrapOr(build.Diagnostics{}))
	}
	executed := vm.Run(compiled.Value().UnwrapOr(ir.Program{}))
	if err := executed.Error(); err.IsSome() {
		return report(args[0], err.UnwrapOr(build.Diagnostics{}))
	}
	value := executed.Value().UnwrapOr(vm.Value{})
	if value.Type == types.Bool {
		fmt.Printf("Bool: %t\n", value.Bool)
	} else {
		fmt.Printf("U8: %d\n", value.Byte)
	}
	return 0
}

func report(source string, err build.Diagnostics) int {
	lean.FoldList(err, struct{}{}, func(diagnostic build.Diagnostic, acc struct{}) struct{} {
		if diagnostic.Span.IsSome() {
			line, column := position([]byte(source), diagnostic.Span.UnwrapOr(build.SourceSpan{}).Start)
			fmt.Fprintf(os.Stderr, "%d:%d: ", line, column)
		}
		fmt.Fprintf(os.Stderr, "%s: %s\n", diagnostic.Stage, diagnostic.Message)
		return acc
	})
	return 1
}

// position converts a byte offset to a line and column. Columns count bytes.
func position(source []byte, offset uint) (line, column int) {
	before := source[:min(offset, uint(len(source)))]
	return bytes.Count(before, []byte("\n")) + 1, len(before) - bytes.LastIndexByte(before, '\n')
}
