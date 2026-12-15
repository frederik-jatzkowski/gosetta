package main

import (
	"fmt"
	"os"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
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
	compiled := compiler.Compile(lean.ByteArrayFromBytes([]byte(args[0])))
	if err := compiled.Error(); err.IsSome() {
		return report(err.UnwrapOr(syntax.CompileError{}))
	}
	executed := vm.Run(compiled.Value().UnwrapOr(ir.Program{}))
	if err := executed.Error(); err.IsSome() {
		return report(err.UnwrapOr(syntax.CompileError{}))
	}
	value := executed.Value().UnwrapOr(vm.Value{})
	if value.Type == types.Bool {
		fmt.Printf("Bool: %t\n", value.Bool)
	} else {
		fmt.Printf("U8: %d\n", value.Byte)
	}
	return 0
}

func report(err syntax.CompileError) int {
	fmt.Fprintf(os.Stderr, "%s: %s\n", err.Stage, err.Message)
	return 1
}
