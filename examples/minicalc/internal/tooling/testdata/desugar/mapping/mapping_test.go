package mapping

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"reflect"
	"strconv"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func TestDesugar(t *testing.T) {
	literal := func(n int64) surface.Expr {
		return surface.Expr{Payload: surface.Literal{Text: strconv.FormatInt(n, 10)}}
	}
	nested := surface.Expr{Payload: surface.Unless{Condition: literal(2), Body: literal(3)}}
	input := surface.Expr{Payload: surface.Unless{Condition: literal(1), Body: surface.Expr{Payload: surface.Group{Inner: nested}}}}
	expected := core.MakeIf(core.MakeNot(core.MakeValue(11)), core.MakeIf(core.MakeNot(core.MakeValue(1112)), core.MakeValue(1213), core.MakeEmpty()), core.MakeEmpty())
	output := Run(input)
	if !output.IsOk() || !reflect.DeepEqual(output.Value().UnwrapOr(core.Expr{}), expected) {
		t.Fatal(output)
	}
	failed := surface.Expr{Payload: surface.Unless{Condition: literal(-1), Body: literal(-2)}}
	failedGroup := surface.Expr{Payload: surface.Group{Inner: literal(-3)}}
	if err := diagnosticstest.First(Run(failedGroup).Error().UnwrapOr(build.Diagnostics{})); err.Message != "group context failed" {
		t.Fatal(err)
	}
	err := diagnosticstest.First(Run(failed).Error().UnwrapOr(build.Diagnostics{}))
	if err.Message != "-1" {
		t.Fatal(err)
	}
}

func TestScopedSequence(t *testing.T) {
	left := surface.Items{Payload: surface.Item{Text: "1"}}
	right := surface.Items{Payload: surface.Item{Text: "2"}}
	pair := surface.Items{Payload: surface.Pair{Left: left, Right: right}}
	input := surface.Expr{Payload: surface.Block{Items: pair}}
	expected := core.MakeBlock(lean.Cons(core.MakeValue(111), lean.Cons(core.MakeValue(102), lean.List[core.Expr]{})))
	output := Run(input)
	if !output.IsOk() || !reflect.DeepEqual(output.Value().UnwrapOr(core.Expr{}), expected) {
		t.Fatal(output)
	}
	invalid := surface.Expr{Payload: surface.Block{Items: surface.Items{Payload: surface.Pair{Left: surface.Items{Payload: surface.Item{Text: "-1"}}, Right: right}}}}
	err := diagnosticstest.First(Run(invalid).Error().UnwrapOr(build.Diagnostics{}))
	if err.Message != "pair context failed" {
		t.Fatal(err)
	}
}
