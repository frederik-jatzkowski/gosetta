package core

import (
	"fmt"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func LowerValue(offset int64, node surface.Literal) lean.Result[Expr, surface.CompileError] {
	if node.Value < 0 {
		return lean.Err[Expr](surface.CompileError{Stage: "lower", Message: fmt.Sprint(node.Value)})
	}
	return lean.Ok[Expr, surface.CompileError](MakeValue(node.Value + offset))
}

type Expr struct{ Payload any }
type Value struct{ Number int64 }
type Not struct{ Value Expr }
type If struct{ Condition, Body, Otherwise Expr }
type Empty struct{}

func MakeValue(value int64) Expr                  { return Expr{Value{value}} }
func MakeNot(value Expr) Expr                     { return Expr{Not{value}} }
func MakeIf(condition, body, otherwise Expr) Expr { return Expr{If{condition, body, otherwise}} }
func MakeEmpty() Expr                             { return Expr{Empty{}} }
