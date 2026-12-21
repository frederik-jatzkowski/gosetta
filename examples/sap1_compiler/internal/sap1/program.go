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
	blocks []block
	data   []uint8
}

// WriteAssembly prints the symbolic code and data sections in lowering order.
func (p Program) WriteAssembly(w io.Writer) error {
	if _, err := fmt.Fprintln(w, ".text"); err != nil {
		return err
	}
	for _, block := range p.blocks {
		if _, err := fmt.Fprintf(w, "L%d:\n", block.label); err != nil {
			return err
		}
		for _, inst := range block.code {
			if err := writeInstruction(w, inst); err != nil {
				return err
			}
		}
		if err := writeTerminator(w, block.end); err != nil {
			return err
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

func writeTerminator(w io.Writer, end terminator) error {
	switch end.op {
	case halt:
		_, err := fmt.Fprintln(w, "  HLT")
		return err
	case jump:
		_, err := fmt.Fprintf(w, "  JMP L%d\n", end.taken)
		return err
	default:
		_, err := fmt.Fprintf(w, "  %s L%d\n  JMP L%d\n", end.op, end.taken, end.otherwise)
		return err
	}
}
