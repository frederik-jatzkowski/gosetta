package projectmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	defgraphmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	symbolsmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

// Project collects the bindings, the bindings that their initializers read, and
// the bindings that the final expression uses.
//
//golean:export
func Project(program optir.Program) defgraphmodel.GraphInput {
	reversed := lean.FoldList(program.Statements, lean.List[optir.Stmt]{}, prependStatement)
	return lean.FoldList(reversed, defgraphmodel.GraphInput{
		Bindings:   lean.List[defgraphmodel.Binding]{},
		Reads:      lean.List[defgraphmodel.ReadsEdge]{},
		ResultUses: references(program.Final, lean.List[symbolsmodel.Key]{}),
	}, addStatement)
}

func prependStatement(stmt optir.Stmt, rest lean.List[optir.Stmt]) lean.List[optir.Stmt] {
	return lean.Cons(stmt, rest)
}

func addStatement(stmt optir.Stmt, rest defgraphmodel.GraphInput) defgraphmodel.GraphInput {
	switch node := stmt.Case().(type) {
	case optir.Noop:
		return rest
	case optir.Let:
		return defgraphmodel.GraphInput{
			Bindings:   lean.Cons(defgraphmodel.Binding{DefKey: node.DefKey}, rest.Bindings),
			Reads:      addReads(node, rest.Reads),
			ResultUses: rest.ResultUses,
		}
	}
	return rest
}

func addReads(binding optir.Let, rest lean.List[defgraphmodel.ReadsEdge]) lean.List[defgraphmodel.ReadsEdge] {
	reads := references(binding.Init, lean.List[symbolsmodel.Key]{})
	reversed := lean.FoldList(reads, lean.List[symbolsmodel.Key]{}, prependReference)
	return lean.FoldList(reversed, readState{From: binding.DefKey, Edges: rest}, prependRead).Edges
}

type readState struct {
	From  symbolsmodel.Key
	Edges lean.List[defgraphmodel.ReadsEdge]
}

func prependReference(key symbolsmodel.Key, rest lean.List[symbolsmodel.Key]) lean.List[symbolsmodel.Key] {
	return lean.Cons(key, rest)
}

func prependRead(key symbolsmodel.Key, state readState) readState {
	edge := defgraphmodel.ReadsEdge{From: state.From, To: key}
	return readState{From: state.From, Edges: lean.Cons(edge, state.Edges)}
}

//golean:termination:by sizeOf expr
func references(expr optir.Expr, rest lean.List[symbolsmodel.Key]) lean.List[symbolsmodel.Key] {
	switch node := expr.Case().(type) {
	case optir.Literal:
		return rest
	case optir.Reference:
		return lean.Cons(node.DefKey, rest)
	case optir.Plus:
		right := references(node.Right, rest)
		return references(node.Left, right)
	case optir.Times:
		right := references(node.Right, rest)
		return references(node.Left, right)
	}
	return rest
}
