package mapping

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func TestDesugar(t *testing.T) {
	literal := func(n int64) surface.Expr { return surface.Expr{Payload: surface.Literal{Value: n}} }
	nested := surface.Expr{Payload: surface.Unless{Condition: literal(2), Body: literal(3)}}
	input := surface.Expr{Payload: surface.Unless{Condition: literal(1), Body: surface.Expr{Payload: surface.Group{Inner: nested}}}}
	expected := core.MakeIf(core.MakeNot(core.MakeValue(11)), core.MakeIf(core.MakeNot(core.MakeValue(1112)), core.MakeValue(1213), core.MakeEmpty()), core.MakeEmpty())
	output := Run(input, 10)
	if !output.IsOk() || !reflect.DeepEqual(output.Value().UnwrapOr(core.Expr{}), expected) {
		t.Fatal(output)
	}
	failed := surface.Expr{Payload: surface.Unless{Condition: literal(-1), Body: literal(-2)}}
	failedGroup := surface.Expr{Payload: surface.Group{Inner: literal(-3)}}
	if err := Run(failedGroup, 10).Error().UnwrapOr(CompileError{}); err.Message != "group context failed" {
		t.Fatal(err)
	}
	err := Run(failed, 10).Error().UnwrapOr(CompileError{})
	if err.Message != "-1" {
		t.Fatal(err)
	}
}

func TestScopedSequence(t *testing.T) {
	left := surface.Items{Payload: surface.Item{Value: 1}}
	right := surface.Items{Payload: surface.Item{Value: 2}}
	pair := surface.Items{Payload: surface.Pair{Left: left, Right: right}}
	input := surface.Expr{Payload: surface.Block{Items: pair}}
	expected := core.MakeBlock(lean.Cons(core.MakeValue(111), lean.Cons(core.MakeValue(102), lean.List[core.Expr]{})))
	output := Run(input, 0)
	if !output.IsOk() || !reflect.DeepEqual(output.Value().UnwrapOr(core.Expr{}), expected) {
		t.Fatal(output)
	}
	err := Run(input, -101).Error().UnwrapOr(CompileError{})
	if err.Message != "pair context failed" {
		t.Fatal(err)
	}
}
