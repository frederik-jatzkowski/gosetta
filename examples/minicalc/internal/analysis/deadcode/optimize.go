package deadcode

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/deadlet"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
)

// Optimize replaces unreachable bindings with no-op statements.
func Optimize(program optir.Program) lean.Result[optir.Program, syntax.CompileError] {
	projected := project.Run(program)
	if err := projected.Error(); err.IsSome() {
		return lean.Err[optir.Program](syntax.CompileError(err.UnwrapOr(defgraph.GraphError{})))
	}
	analyzed := reachability.Run(projected.Value().UnwrapOr(defgraph.Graph{}))
	if err := analyzed.Error(); err.IsSome() {
		return lean.Err[optir.Program](syntax.CompileError(err.UnwrapOr(reachability.AnalysisError{})))
	}
	result := deadlet.Run(program, analyzed.Value().UnwrapOr(reachability.Index{}))
	return lean.Ok[optir.Program, syntax.CompileError](result.Value)
}
