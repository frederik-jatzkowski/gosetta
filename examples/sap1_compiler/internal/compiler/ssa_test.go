package compiler

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/assembly"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func ssaList[T any](items ...T) lean.List[T] {
	var result lean.List[T]
	for i := len(items) - 1; i >= 0; i-- {
		result = lean.Cons(items[i], result)
	}
	return result
}

func TestParallelBackedgeTransfers(t *testing.T) {
	x, y := ssa.Register{Site: 1}, ssa.Register{Site: 2}
	yes, no := ssa.Register{Site: 3, Type: typedir.Bool}, ssa.Register{Site: 4, Type: typedir.Bool}
	left, right, again := ssa.Register{Site: 5}, ssa.Register{Site: 6}, ssa.Register{Site: 7, Type: typedir.Bool}
	entry := ssa.MakeBlock(0, ssaList[ssa.Parameter](), ssaList(
		ssa.MakeLiteral(x, 1), ssa.MakeLiteral(y, 2), ssa.MakeLiteral(yes, 1), ssa.MakeLiteral(no, 0),
	), ssa.MakeJump(ssa.MakeEdge(8, ssaList(ssa.MakeParameter(x), ssa.MakeParameter(y), ssa.MakeParameter(yes)))))
	body := ssa.MakeBlock(8, ssaList(ssa.MakeParameter(left), ssa.MakeParameter(right), ssa.MakeParameter(again)),
		ssaList[ssa.Instruction](), ssa.MakeBranch(again,
			ssa.MakeEdge(8, ssaList(ssa.MakeParameter(right), ssa.MakeParameter(left), ssa.MakeParameter(no))),
			ssa.MakeEdge(16, ssaList[ssa.Parameter]()),
		))
	done := ssa.MakeBlock(16, ssaList[ssa.Parameter](), ssaList(ssa.MakeOutput(left), ssa.MakeOutput(right)), ssa.MakeHalt())
	program := ssa.MakeProgram(ssaList(entry, body, done))
	settings := build.Settings{}
	checked := analysis.Validate(settings, program)
	if err := checked.Error(); err.IsSome() {
		t.Fatal(messages(err.UnwrapOr(build.Diagnostics{})))
	}
	result := backend.Run(settings, program)
	if err := result.Error(); err.IsSome() {
		t.Fatal(messages(err.UnwrapOr(build.Diagnostics{})))
	}
	var listing bytes.Buffer
	if err := assembly.Write(&listing, result.Value().UnwrapOr(machine.Program{})); err != nil {
		t.Fatal(err)
	}
	got, halted, _ := readListing(t, listing.String()).execute(300)
	if !halted || !slices.Equal(got, []byte{2, 1}) {
		t.Fatalf("parallel copy produced %v, halted %v", got, halted)
	}
}

func TestInvalidSSA(t *testing.T) {
	value := ssa.Register{Site: 1}
	condition := ssa.Register{Site: 2, Type: typedir.Bool}
	blank := ssaList[ssa.Parameter]()
	noArgs := ssaList[ssa.Parameter]()
	entry := ssa.MakeBlock(0, blank, ssaList(ssa.MakeLiteral(condition, 1)),
		ssa.MakeBranch(condition, ssa.MakeEdge(8, noArgs), ssa.MakeEdge(16, noArgs)))
	yes := ssa.MakeBlock(8, blank, ssaList(ssa.MakeLiteral(value, 7)),
		ssa.MakeJump(ssa.MakeEdge(24, noArgs)))
	no := ssa.MakeBlock(16, blank, ssaList[ssa.Instruction](),
		ssa.MakeJump(ssa.MakeEdge(24, noArgs)))
	for _, tc := range []struct {
		name    string
		join    ssa.Block
		message string
	}{
		{"non-dominating definition", ssa.MakeBlock(24, blank, ssaList(ssa.MakeOutput(value)), ssa.MakeHalt()), "does not dominate"},
		{"wrong edge arity", ssa.MakeBlock(24, ssaList(ssa.MakeParameter(ssa.Register{Site: 3})), ssaList[ssa.Instruction](), ssa.MakeHalt()), "argument count"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analysis.Validate(build.Settings{}, ssa.MakeProgram(ssaList(entry, yes, no, tc.join)))
			if result.IsOk() || !strings.Contains(messages(result.Error().UnwrapOr(build.Diagnostics{})), tc.message) {
				t.Fatalf("expected SSA error containing %q, got %q", tc.message, messages(result.Error().UnwrapOr(build.Diagnostics{})))
			}
		})
	}
}
