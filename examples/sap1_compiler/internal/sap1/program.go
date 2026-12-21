// Package sap1 lowers typed source into symbolic SAP-1 assembly.
package sap1

import (
	"fmt"
	"io"
)

type label int
type slot int

type opcode string

const (
	loadImmediate opcode = "LAI"
	loadMemory    opcode = "LAM"
	store         opcode = "STA"
	add           opcode = "ADD"
	sub           opcode = "SUB"
	jumpZero      opcode = "JZ"
	jumpCarry     opcode = "JC"
	jump          opcode = "JMP"
	output        opcode = "OUT"
	halt          opcode = "HLT"
)

type instruction struct {
	op        opcode
	data      slot
	immediate uint8
}

type terminator struct {
	op        opcode
	taken     label
	otherwise label
}

type block struct {
	label label
	code  []instruction
	end   terminator
}

// Program holds code blocks and data independently of their physical layout.
type Program struct {
	blocks       []block
	data         []uint8
	fallthroughs bool
}

// Size returns the number of emitted instruction and data bytes.
func (p Program) Size() (instructions, data int) {
	for i, block := range p.blocks {
		instructions += len(block.code) + len(p.endInstructions(i))
	}
	return instructions, len(p.data)
}

type branchInstruction struct {
	op     opcode
	target label
}

func (p Program) endInstructions(index int) []branchInstruction {
	end := p.blocks[index].end
	fallsTo := func(target label) bool {
		return p.fallthroughs && index+1 < len(p.blocks) && p.blocks[index+1].label == target
	}
	switch end.op {
	case halt:
		return []branchInstruction{{op: halt}}
	case jump:
		if fallsTo(end.taken) {
			return nil
		}
		return []branchInstruction{{op: jump, target: end.taken}}
	default:
		branch := branchInstruction{op: end.op, target: end.taken}
		if fallsTo(end.otherwise) {
			return []branchInstruction{branch}
		}
		return []branchInstruction{branch, {op: jump, target: end.otherwise}}
	}
}

// WriteAssembly prints the symbolic code and data sections in emission order.
func (p Program) WriteAssembly(w io.Writer) error {
	if _, err := fmt.Fprintln(w, ".text"); err != nil {
		return err
	}
	for i, block := range p.blocks {
		if _, err := fmt.Fprintf(w, "L%d:\n", block.label); err != nil {
			return err
		}
		for _, inst := range block.code {
			if err := writeInstruction(w, inst); err != nil {
				return err
			}
		}
		for _, branch := range p.endInstructions(i) {
			var err error
			if branch.op == halt {
				_, err = fmt.Fprintln(w, "  HLT")
			} else {
				_, err = fmt.Fprintf(w, "  %s L%d\n", branch.op, branch.target)
			}
			if err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintln(w, ".data"); err != nil {
		return err
	}
	for addr, value := range p.data {
		if _, err := fmt.Fprintf(w, "D%d: .byte 0x%02X\n", addr, value); err != nil {
			return err
		}
	}
	return nil
}

func writeInstruction(w io.Writer, inst instruction) error {
	switch inst.op {
	case loadImmediate:
		_, err := fmt.Fprintf(w, "  %s 0x%X\n", inst.op, inst.immediate)
		return err
	case loadMemory, store, add, sub:
		_, err := fmt.Fprintf(w, "  %s D%d\n", inst.op, inst.data)
		return err
	default:
		_, err := fmt.Fprintf(w, "  %s\n", inst.op)
		return err
	}
}
