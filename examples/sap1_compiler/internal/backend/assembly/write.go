// Package assembly formats the symbolic SAP-1 machine IR.
package assembly

import (
	"bytes"
	"fmt"
	"io"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type symbols struct {
	labels map[machine.Label]int
	slots  map[machine.Slot]int
}

func list[T any](input lean.List[T]) []T {
	return lean.FoldList(input, nil, func(item T, items []T) []T { return append(items, item) })
}

// Write emits ordered code and data sections using symbolic addresses.
func Write(w io.Writer, program machine.Program) error {
	var blocks []machine.Block
	var data []machine.Data
	for _, fragment := range list(program.Fragments) {
		blocks = append(blocks, list(fragment.Blocks)...)
		data = append(data, list(fragment.Data)...)
	}
	names := symbols{labels: make(map[machine.Label]int, len(blocks)), slots: make(map[machine.Slot]int, len(data))}
	for i, block := range blocks {
		if _, exists := names.labels[block.Label]; exists {
			return fmt.Errorf("duplicate machine label %+v", block.Label)
		}
		names.labels[block.Label] = i
	}
	for i, item := range data {
		if _, exists := names.slots[item.Slot]; exists {
			return fmt.Errorf("duplicate machine slot %+v", item.Slot)
		}
		names.slots[item.Slot] = i
	}
	var text bytes.Buffer
	fmt.Fprintln(&text, ".text")
	for i, block := range blocks {
		fmt.Fprintf(&text, "L%d:\n", i)
		for _, inst := range list(block.Code) {
			if err := names.instruction(&text, inst); err != nil {
				return err
			}
		}
		if err := names.terminator(&text, block.End, i+1); err != nil {
			return err
		}
	}
	fmt.Fprintln(&text, ".data")
	for i, item := range data {
		fmt.Fprintf(&text, "D%d: .byte 0x%02X\n", i, item.Value)
	}
	_, err := text.WriteTo(w)
	return err
}

func (s symbols) instruction(w *bytes.Buffer, inst machine.Instruction) error {
	switch node := inst.Case().(type) {
	case machine.Immediate:
		fmt.Fprintf(w, "  LAI 0x%X\n", node.Value)
	case machine.Memory:
		ops := [...]string{"LAM", "STA", "ADD", "SUB"}
		slot, ok := s.slots[node.Slot]
		if !ok || int(node.Op) >= len(ops) {
			return fmt.Errorf("invalid memory instruction %+v", node)
		}
		fmt.Fprintf(w, "  %s D%d\n", ops[node.Op], slot)
	case machine.Output:
		fmt.Fprintln(w, "  OUT")
	default:
		return fmt.Errorf("unknown machine instruction %T", node)
	}
	return nil
}

func (s symbols) jump(w *bytes.Buffer, opcode string, target machine.Label) error {
	label, ok := s.labels[target]
	if !ok {
		return fmt.Errorf("unknown machine label %+v", target)
	}
	fmt.Fprintf(w, "  %s L%d\n", opcode, label)
	return nil
}

func (s symbols) terminator(w *bytes.Buffer, end machine.End, next int) error {
	switch node := end.Case().(type) {
	case machine.Halt:
		fmt.Fprintln(w, "  HLT")
		return nil
	case machine.Jump:
		return s.jump(w, "JMP", node.Target)
	case machine.Fallthrough:
		if target, ok := s.labels[node.Target]; !ok || target != next {
			return fmt.Errorf("fallthrough target must be the next machine block %+v", node.Target)
		}
		return nil
	case machine.Branch:
		op := "JZ"
		if node.Flag == machine.Carry {
			op = "JC"
		}
		if err := s.jump(w, op, node.Set); err != nil {
			return err
		}
		return s.jump(w, "JMP", node.Clear)
	default:
		return fmt.Errorf("unknown machine terminator %T", node)
	}
}
