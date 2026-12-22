//go:build !gosettagen

package analysis

import (
	"fmt"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

type location struct {
	Block    uint64
	Before   int
	Register ssa.Register
}

type valueID struct {
	Site, Role uint64
	Binding    uint32
}

func identity(reg ssa.Register) valueID {
	return valueID{Site: reg.Site, Role: reg.Role, Binding: reg.Binding}
}

type validator struct {
	blocks      map[uint64][]ssa.Parameter
	definitions map[valueID]location
	facts       map[uint64]dominancemodel.Fact
}

// Validate checks edge and definition invariants before instruction selection.
func Validate(settings build.Settings, program ssa.Program) lean.Result[ssa.Program, build.Diagnostics] {
	result := Run(settings, program)
	if failure := result.Error(); failure.IsSome() {
		return lean.Err[ssa.Program](failure.UnwrapOr(build.Diagnostics{}))
	}
	facts := result.Value().UnwrapOr(Results{})
	v := validator{blocks: make(map[uint64][]ssa.Parameter), definitions: make(map[valueID]location), facts: make(map[uint64]dominancemodel.Fact)}
	vertices := facts.Value0.Blocks()
	for i := range vertices.Size() {
		block := vertices.Get(i).UnwrapOr(graphmodel.Block{})
		v.facts[block.ID] = facts.Value1.Lookup(uint64(i)).UnwrapOr(dominancemodel.Fact{})
	}
	blocks := asSlice(program.Blocks)
	if len(blocks) == 0 || blocks[0].ID != 0 || !blocks[0].Parameters.IsEmpty() {
		return invalid("entry must be the first block and have no parameters")
	}
	for _, block := range blocks {
		v.blocks[block.ID] = asSlice(block.Parameters)
		for _, def := range blockDefinitions(block) {
			id := identity(def.Register)
			if _, exists := v.definitions[id]; exists {
				return invalid(fmt.Sprintf("duplicate SSA definition %+v", id))
			}
			if def.Register.Type != typedir.U8 && def.Register.Type != typedir.Bool {
				return invalid(fmt.Sprintf("invalid SSA register type at %+v", id))
			}
			v.definitions[id] = def
		}
	}
	for _, block := range blocks {
		if err := v.checkBlock(block); err != nil {
			return invalid(err.Error())
		}
	}
	return lean.Ok[ssa.Program, build.Diagnostics](program)
}

func asSlice[T any](list lean.List[T]) []T {
	return lean.FoldList(list, nil, func(item T, values []T) []T { return append(values, item) })
}

func invalid(message string) lean.Result[ssa.Program, build.Diagnostics] {
	diagnostic := build.NewDiagnostic("ssa", "ssa.invalid", message, lean.None[build.SourceSpan]())
	return lean.Err[ssa.Program](lean.Cons(diagnostic, build.Diagnostics{}))
}

func blockDefinitions(block ssa.Block) []location {
	var defs []location
	for _, p := range asSlice(block.Parameters) {
		defs = append(defs, location{Block: block.ID, Before: -1, Register: p.Register})
	}
	for i, inst := range asSlice(block.Code) {
		if reg, ok := definition(inst); ok {
			defs = append(defs, location{Block: block.ID, Before: i, Register: reg})
		}
	}
	return defs
}

func definition(inst ssa.Instruction) (ssa.Register, bool) {
	switch node := inst.Case().(type) {
	case ssa.Literal:
		return node.Result, true
	case ssa.StaticLiteral:
		return node.Result, true
	case ssa.Copy:
		return node.Result, true
	case ssa.Binary:
		return node.Result, true
	case ssa.Not:
		return node.Result, true
	default:
		return ssa.Register{}, false
	}
}

func (v validator) checkUse(reg ssa.Register, block uint64, position int) error {
	def, ok := v.definitions[identity(reg)]
	if !ok || def.Register.Type != reg.Type {
		return fmt.Errorf("undefined or mistyped SSA use %+v", reg)
	}
	if def.Block == block {
		if def.Before >= position {
			return fmt.Errorf("SSA definition %+v must precede its use", reg)
		}
		return nil
	}
	fact := v.facts[block]
	if !fact.Dominators.Find(def.Block).UnwrapOr(false) {
		return fmt.Errorf("definition of %+v does not dominate block %d", reg, block)
	}
	return nil
}

func (v validator) checkBlock(block ssa.Block) error {
	if !v.facts[block.ID].Reachable {
		return fmt.Errorf("unreachable SSA block %d", block.ID)
	}
	code := asSlice(block.Code)
	for i, inst := range code {
		if !validInstruction(inst) {
			return fmt.Errorf("invalid instruction types in block %d at position %d", block.ID, i)
		}
		for _, read := range uses(inst) {
			if err := v.checkUse(read, block.ID, i); err != nil {
				return err
			}
		}
	}
	switch end := block.End.Case().(type) {
	case ssa.Halt:
		return nil
	case ssa.Jump:
		return v.checkEdge(end.Edge, block.ID, len(code))
	case ssa.Branch:
		if end.Condition.Type != typedir.Bool {
			return fmt.Errorf("branch in block %d requires Bool", block.ID)
		}
		if err := v.checkUse(end.Condition, block.ID, len(code)); err != nil {
			return err
		}
		return v.checkBranchEdges(end.Yes, end.No, block.ID, len(code))
	case ssa.CompareBranch:
		if !end.Operator.IsComparison() || end.Left.Type != typedir.U8 || end.Right.Type != typedir.U8 {
			return fmt.Errorf("comparison branch in block %d requires a comparison of U8 operands", block.ID)
		}
		if err := v.checkUse(end.Left, block.ID, len(code)); err != nil {
			return err
		}
		if err := v.checkUse(end.Right, block.ID, len(code)); err != nil {
			return err
		}
		return v.checkBranchEdges(end.Yes, end.No, block.ID, len(code))
	}
	return fmt.Errorf("unknown terminator in block %d", block.ID)
}

func (v validator) checkBranchEdges(yes, no ssa.Edge, block uint64, position int) error {
	if err := v.checkEdge(yes, block, position); err != nil {
		return err
	}
	return v.checkEdge(no, block, position)
}

func validInstruction(inst ssa.Instruction) bool {
	switch node := inst.Case().(type) {
	case ssa.Literal:
		if node.Result.Type == typedir.Bool {
			return node.Value == 0 || node.Value == 1
		}
		return node.Result.Type == typedir.U8 && node.Value >= 0 && node.Value <= 255
	case ssa.StaticLiteral:
		return node.Result.Type == typedir.U8 && node.Value >= 0 && node.Value <= 255
	case ssa.Copy:
		return node.Result.Type == node.Source.Type
	case ssa.Binary:
		if node.Left.Type != typedir.U8 || node.Right.Type != typedir.U8 {
			return false
		}
		switch node.Operator {
		case ssa.Add, ssa.Sub:
			return node.Result.Type == typedir.U8
		case ssa.Equal, ssa.NotEqual, ssa.Less:
			return node.Result.Type == typedir.Bool
		}
		return false
	case ssa.Not:
		return node.Result.Type == typedir.Bool && node.Operand.Type == typedir.Bool
	case ssa.Output:
		return node.Value.Type == typedir.U8
	default:
		return false
	}
}

func uses(inst ssa.Instruction) []ssa.Register {
	switch node := inst.Case().(type) {
	case ssa.Copy:
		return []ssa.Register{node.Source}
	case ssa.Binary:
		return []ssa.Register{node.Left, node.Right}
	case ssa.Not:
		return []ssa.Register{node.Operand}
	case ssa.Output:
		return []ssa.Register{node.Value}
	default:
		return nil
	}
}

func (v validator) checkEdge(edge ssa.Edge, block uint64, position int) error {
	params, exists := v.blocks[edge.Target]
	args := asSlice(edge.Arguments)
	if !exists || len(args) != len(params) {
		return fmt.Errorf("invalid edge from block %d to %d: argument count does not match parameters", block, edge.Target)
	}
	for i, arg := range args {
		if arg.Register.Type != params[i].Register.Type {
			return fmt.Errorf("edge from block %d to %d has a mistyped argument", block, edge.Target)
		}
		if err := v.checkUse(arg.Register, block, position); err != nil {
			return err
		}
	}
	return nil
}
