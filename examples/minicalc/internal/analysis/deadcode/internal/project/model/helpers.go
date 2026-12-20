//golean:verify:import examples.minicalc.internal.analysis.deadcode.internal.project.model.termination
package projectmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	defgraphmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	symbolsmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

//golean:export
func Bindings(binding optir.Let) lean.List[defgraphmodel.Binding] {
	return lean.Cons(defgraphmodel.Binding{DefKey: binding.DefKey}, lean.List[defgraphmodel.Binding]{})
}

//golean:export
func InitializerReads(binding optir.Let) lean.List[defgraphmodel.ReadsEdge] {
	refs := references(binding.Init, lean.List[symbolsmodel.Key]{})
	reversed := lean.FoldList(refs, lean.List[symbolsmodel.Key]{}, prependReference)
	state := lean.FoldList(reversed, readState{From: binding.DefKey, Edges: lean.List[defgraphmodel.ReadsEdge]{}}, prependRead)
	return state.Edges
}

//golean:export
func FinalUses(program optir.Program) lean.List[symbolsmodel.Key] {
	return references(program.Final, lean.List[symbolsmodel.Key]{})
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
