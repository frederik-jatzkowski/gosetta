package prunemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type retained struct {
	Reachability reachabilitymodel.Index
	Reversed     lean.List[ssa.Block]
	Changed      bool
}

func retain(block ssa.Block, state retained) retained {
	if !state.Reachability.Lookup(block.ID).UnwrapOr(true) {
		return retained{Reachability: state.Reachability, Reversed: state.Reversed, Changed: true}
	}
	return retained{Reachability: state.Reachability, Reversed: lean.Cons(block, state.Reversed), Changed: state.Changed}
}

func prepend(block ssa.Block, blocks lean.List[ssa.Block]) lean.List[ssa.Block] {
	return lean.Cons(block, blocks)
}

//golean:export
func PruneProgram(index reachabilitymodel.Index, program ssa.Program) lean.Option[ssa.Program] {
	empty := lean.List[ssa.Block]{}
	result := lean.FoldList(program.Blocks, retained{Reachability: index, Reversed: empty, Changed: false}, retain)
	if !result.Changed {
		return lean.None[ssa.Program]()
	}
	return lean.Some(ssa.MakeProgram(lean.FoldList(result.Reversed, empty, prepend)))
}
