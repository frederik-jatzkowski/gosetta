package mapping

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func TestDesugar(t *testing.T) {
	literal := func(n int64) surface.Expr { return surface.Expr{Payload: surface.Literal{Value: n}} }
	nested := surface.Expr{Payload: surface.Unless{Condition: literal(2), Body: literal(3)}}
	input := surface.Expr{Payload: surface.Unless{Condition: literal(1), Body: surface.Expr{Payload: surface.Group{Inner: nested}}}}
	expected := core.MakeIf(core.MakeNot(core.MakeValue(11)), core.MakeIf(core.MakeNot(core.MakeValue(12)), core.MakeValue(13), core.MakeEmpty()), core.MakeEmpty())
	output := Run(input, 10)
	if !output.IsOk() || !reflect.DeepEqual(output.Value().UnwrapOr(core.Expr{}), expected) {
		t.Fatal(output)
	}
	failed := surface.Expr{Payload: surface.Unless{Condition: literal(-1), Body: literal(-2)}}
	err := Run(failed, 10).Error().UnwrapOr(surface.CompileError{})
	if err.Message != "-1" {
		t.Fatal(err)
	}
}
