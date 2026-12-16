package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
)

// Compile translates source into executable stack IR.
func Compile(source lean.ByteArray) lean.Result[ir.Program, syntax.CompileError] {
	parsed := parser.Parse(source)
	if err := parsed.Error(); err.IsSome() {
		return fail(err)
	}
	program := parsed.Value().UnwrapOr(syntax.Program{})
	collected := symbols.Run(program)
	if err := collected.Error(); err.IsSome() {
		return fail(err)
	}
	bindings := resolved.Run(program, collected.Value().UnwrapOr(symbols.DefTable{}))
	if err := bindings.Error(); err.IsSome() {
		return fail(err)
	}
	declarations := declared.Run(bindings.Value().UnwrapOr(resolved.Program{}))
	if err := declarations.Error(); err.IsSome() {
		return fail(err)
	}
	output := declarations.Value().UnwrapOr(declared.Output{})
	annotations := inferred.Run(output.Program, output.Index)
	if err := annotations.Error(); err.IsSome() {
		return fail(err)
	}
	checked := validation.Run(annotations.Value().UnwrapOr(inferred.Program{}))
	if err := checked.Error(); err.IsSome() {
		return fail(err)
	}
	result := lowered.Run(checked.Value().UnwrapOr(inferred.Program{}), lowered.Context{})
	if err := result.Error(); err.IsSome() {
		return fail(err)
	}
	return lean.Ok[ir.Program, syntax.CompileError](result.Value().UnwrapOr(ir.Program{}))
}

func fail[E ~struct{ Stage, Message string }](err lean.Option[E]) lean.Result[ir.Program, syntax.CompileError] {
	var zero E
	return lean.Err[ir.Program](syntax.CompileError(err.UnwrapOr(zero)))
}
