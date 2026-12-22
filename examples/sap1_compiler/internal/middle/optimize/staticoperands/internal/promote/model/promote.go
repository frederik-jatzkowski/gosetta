package promotemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

type uses struct {
	Register ssa.Register
	Right    bool
	Other    bool
}

func (u uses) readOther(register ssa.Register) uses {
	return uses{Register: u.Register, Right: u.Right, Other: u.Other || u.Register.Equals(register)}
}

func (u uses) readOperands(left, right ssa.Register) uses {
	return uses{Register: u.Register, Right: u.Right || u.Register.Equals(right), Other: u.Other || u.Register.Equals(left)}
}

func instructionUses(inst ssa.Instruction, state uses) uses {
	switch node := inst.Case().(type) {
	case ssa.Binary:
		return state.readOperands(node.Left, node.Right)
	case ssa.Copy:
		return state.readOther(node.Source)
	case ssa.Not:
		return state.readOther(node.Operand)
	case ssa.Output:
		return state.readOther(node.Value)
	case ssa.Literal:
	case ssa.StaticLiteral:
	}
	return state
}

func argumentUses(arg ssa.Parameter, state uses) uses {
	return state.readOther(arg.Register)
}

func edgeUses(edge ssa.Edge, state uses) uses {
	return lean.FoldList(edge.Arguments, state, argumentUses)
}

func blockUses(block ssa.Block, state uses) uses {
	if state.Other {
		return state
	}
	code := lean.FoldList(block.Code, state, instructionUses)
	switch node := block.End.Case().(type) {
	case ssa.Jump:
		return edgeUses(node.Edge, code)
	case ssa.Branch:
		return edgeUses(node.No, edgeUses(node.Yes, code.readOther(node.Condition)))
	case ssa.CompareBranch:
		return edgeUses(node.No, edgeUses(node.Yes, code.readOperands(node.Left, node.Right)))
	case ssa.Halt:
	}
	return code
}

type codeRewrite struct {
	Program  ssa.Program
	Reversed lean.List[ssa.Instruction]
	Changed  bool
}

func rewriteInstruction(inst ssa.Instruction, state codeRewrite) codeRewrite {
	switch node := inst.Case().(type) {
	case ssa.Literal:
		if node.Result.Type == typedir.U8 && node.Value >= 0 && node.Value <= 255 {
			usage := lean.FoldList(state.Program.Blocks, uses{Register: node.Result, Right: false, Other: false}, blockUses)
			if usage.Right && !usage.Other {
				promoted := ssa.MakeStaticLiteral(node.Result, node.Value)
				return codeRewrite{Program: state.Program, Reversed: lean.Cons(promoted, state.Reversed), Changed: true}
			}
		}
	case ssa.StaticLiteral:
	case ssa.Copy:
	case ssa.Binary:
	case ssa.Not:
	case ssa.Output:
	}
	return codeRewrite{Program: state.Program, Reversed: lean.Cons(inst, state.Reversed), Changed: state.Changed}
}

func prependInstruction(inst ssa.Instruction, tail lean.List[ssa.Instruction]) lean.List[ssa.Instruction] {
	return lean.Cons(inst, tail)
}

type blockRewrite struct {
	Program  ssa.Program
	Reversed lean.List[ssa.Block]
	Changed  bool
}

func rewriteBlock(block ssa.Block, state blockRewrite) blockRewrite {
	empty := lean.List[ssa.Instruction]{}
	code := lean.FoldList(block.Code, codeRewrite{Program: state.Program, Reversed: empty, Changed: false}, rewriteInstruction)
	if !code.Changed {
		return blockRewrite{Program: state.Program, Reversed: lean.Cons(block, state.Reversed), Changed: state.Changed}
	}
	updated := ssa.MakeBlock(block.ID, block.Parameters, lean.FoldList(code.Reversed, empty, prependInstruction), block.End)
	return blockRewrite{Program: state.Program, Reversed: lean.Cons(updated, state.Reversed), Changed: true}
}

func prependBlock(block ssa.Block, tail lean.List[ssa.Block]) lean.List[ssa.Block] {
	return lean.Cons(block, tail)
}

//golean:export
func RewriteProgram(program ssa.Program) lean.Option[ssa.Program] {
	empty := lean.List[ssa.Block]{}
	result := lean.FoldList(program.Blocks, blockRewrite{Program: program, Reversed: empty, Changed: false}, rewriteBlock)
	if !result.Changed {
		return lean.None[ssa.Program]()
	}
	return lean.Some(ssa.MakeProgram(lean.FoldList(result.Reversed, empty, prependBlock)))
}
