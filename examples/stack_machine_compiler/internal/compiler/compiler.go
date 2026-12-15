package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax/parser"
)

// Compile parses source and passes the resulting AST to CompileAST.
func Compile(source lean.ByteArray) lean.Result[ir.Program, syntax.CompileError] {
	parsed := parser.Parse(source)
	if err := parsed.Error(); err.IsSome() {
		return lean.Err[ir.Program](err.UnwrapOr(syntax.CompileError{}))
	}
	return model.CompileAST(parsed.Value().UnwrapOr(syntax.Program{}))
}
