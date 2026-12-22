package foldmodel

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func TestFoldBlock(t *testing.T) {
	zero := ssa.Register{Site: 1, Type: typedir.U8}
	one := ssa.Register{Site: 2, Type: typedir.U8}
	param := ssa.Register{Site: 2, Binding: 1, Type: typedir.U8}
	high := ssa.Register{Site: 3, Type: typedir.U8}
	sum := ssa.Register{Site: 4, Type: typedir.U8}
	less := ssa.Register{Site: 5, Type: typedir.Bool}
	not := ssa.Register{Site: 6, Type: typedir.Bool}
	unknown := ssa.Register{Site: 7, Type: typedir.U8}

	params := items(ssa.MakeParameter(param))
	end := ssa.MakeBranch(not, ssa.MakeEdge(1, lean.List[ssa.Parameter]{}), ssa.MakeEdge(2, lean.List[ssa.Parameter]{}))
	untouched := ssa.MakeBinary(unknown, ssa.Add, param, one)
	block := ssa.MakeBlock(0, params, items(
		ssa.MakeLiteral(zero, 0), ssa.MakeLiteral(one, 1),
		ssa.MakeBinary(high, ssa.Sub, zero, one),
		ssa.MakeBinary(sum, ssa.Add, high, one),
		ssa.MakeBinary(less, ssa.Less, sum, high), ssa.MakeNot(not, less),
		untouched,
	), end)
	want := ssa.MakeBlock(0, params, items(
		ssa.MakeLiteral(zero, 0), ssa.MakeLiteral(one, 1), ssa.MakeLiteral(high, 255),
		ssa.MakeLiteral(sum, 0), ssa.MakeLiteral(less, 1), ssa.MakeLiteral(not, 0), untouched,
	), end)
	got := FoldBlock(block)
	if !got.IsSome() || !reflect.DeepEqual(got.UnwrapOr(block), want) {
		t.Fatal("unexpected folded block")
	}
	if FoldBlock(want).IsSome() {
		t.Fatal("folded block should be stable on a second pass")
	}
}

func items[T any](values ...T) lean.List[T] {
	var list lean.List[T]
	for i := len(values) - 1; i >= 0; i-- {
		list = lean.Cons(values[i], list)
	}
	return list
}
