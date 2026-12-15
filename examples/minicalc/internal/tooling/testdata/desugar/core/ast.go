package core

import (
	"fmt"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func LowerValue(value int64) lean.Result[Expr, surface.CompileError] {
	if value < 0 {
		return lean.Err[Expr](surface.CompileError{Stage: "lower", Message: fmt.Sprint(value)})
	}
	return lean.Ok[Expr, surface.CompileError](MakeValue(value))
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
