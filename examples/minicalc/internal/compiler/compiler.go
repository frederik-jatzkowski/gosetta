package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/structured"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/structured/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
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
	bindings := resolved.Run(program, collected.Value().UnwrapOr(symbolsmodel.DefTable{}))
	if err := bindings.Error(); err.IsSome() {
		return fail(err)
	}
	declarations := declared.Run(bindings.Value().UnwrapOr(resolvedmodel.Program{}))
	if err := declarations.Error(); err.IsSome() {
		return fail(err)
	}
	output := declarations.Value().UnwrapOr(declaredmodel.Output{})
	annotations := inferred.Run(output.Program, output.Index)
	if err := annotations.Error(); err.IsSome() {
		return fail(err)
	}
	checked := validation.Run(annotations.Value().UnwrapOr(inferredmodel.Program{}))
	if err := checked.Error(); err.IsSome() {
		return fail(err)
	}
	prepared := structured.Run(checked.Value().UnwrapOr(inferredmodel.Program{}), structuredmodel.Context{})
	if err := prepared.Error(); err.IsSome() {
		return fail(err)
	}
	optimized := deadcode.Optimize(prepared.Value().UnwrapOr(optir.Program{}))
	if err := optimized.Error(); err.IsSome() {
		return fail(err)
	}
	result := lowered.Run(optimized.Value().UnwrapOr(optir.Program{}), loweredmodel.Context{})
	if err := result.Error(); err.IsSome() {
		return fail(err)
	}
	return lean.Ok[ir.Program, syntax.CompileError](result.Value().UnwrapOr(ir.Program{}))
}

func fail[E ~struct{ Stage, Message string }](err lean.Option[E]) lean.Result[ir.Program, syntax.CompileError] {
	var zero E
	return lean.Err[ir.Program](syntax.CompileError(err.UnwrapOr(zero)))
}
