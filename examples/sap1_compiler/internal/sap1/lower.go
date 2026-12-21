package sap1

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/typedir"
)

type lowerer struct {
	program  Program
	next     label
	bindings map[symbolsmodel.Key]slot
}

// Lower selects SAP-1 instructions and leaves code and data addresses symbolic.
func Lower(input typedir.Program) Program {
	l := lowerer{bindings: make(map[symbolsmodel.Key]slot)}
	l.begin(l.newLabel())
	l.statements(input.Statements)
	if l.open() {
		l.end(terminator{op: halt})
	}
	return l.program
}

func (l *lowerer) newLabel() label {
	next := l.next
	l.next++
	return next
}

func (l *lowerer) begin(at label) {
	l.program.blocks = append(l.program.blocks, block{label: at})
}

func (l *lowerer) current() *block {
	return &l.program.blocks[len(l.program.blocks)-1]
}

func (l *lowerer) open() bool { return l.current().end.op == "" }

func (l *lowerer) end(end terminator) { l.current().end = end }

func (l *lowerer) goTo(target label) { l.end(terminator{op: jump, taken: target}) }

func (l *lowerer) emit(inst instruction) {
	current := l.current()
	current.code = append(current.code, inst)
}

func (l *lowerer) allocate(value uint8) slot {
	next := slot(len(l.program.data))
	l.program.data = append(l.program.data, value)
	return next
}

func (l *lowerer) statements(input lean.List[typedir.Stmt]) {
	lean.FoldListUntil(input, l, func(stmt typedir.Stmt, state *lowerer) lean.FoldControl[*lowerer] {
		state.statement(stmt)
		return lean.FoldControl[*lowerer]{State: state, Stop: !state.open()}
	})
}

func (l *lowerer) statement(stmt typedir.Stmt) {
	switch node := stmt.Case().(type) {
	case typedir.Let:
		l.value(node.Value)
		addr := l.allocate(0)
		l.bindings[node.DefKey] = addr
		l.emit(instruction{op: store, data: addr})
	case typedir.Assign:
		l.value(node.Value)
		l.emit(instruction{op: store, data: l.bindings[node.DefKey]})
	case typedir.Print:
		l.value(node.Value)
		l.emit(instruction{op: output})
	case typedir.If:
		l.ifThenElse(node)
	case typedir.While:
		l.while(node)
	case typedir.Return:
		l.end(terminator{op: halt})
	}
}

func (l *lowerer) ifThenElse(node typedir.If) {
	yes, no, join := l.newLabel(), l.newLabel(), l.newLabel()
	l.condition(node.Condition, yes, no)
	l.begin(yes)
	l.statements(node.Then)
	thenContinues := l.open()
	if thenContinues {
		l.goTo(join)
	}
	l.begin(no)
	l.statements(node.Else)
	elseContinues := l.open()
	if elseContinues {
		l.goTo(join)
	}
	if thenContinues || elseContinues {
		l.begin(join)
	}
}

func (l *lowerer) while(node typedir.While) {
	check, body, done := l.newLabel(), l.newLabel(), l.newLabel()
	l.goTo(check)
	l.begin(check)
	l.condition(node.Condition, body, done)
	l.begin(body)
	l.statements(node.Body)
	if l.open() {
		l.goTo(check)
	}
	l.begin(done)
}

func (l *lowerer) value(expr typedir.Expr) {
	switch node := expr.Case().(type) {
	case typedir.Integer:
		l.literal(uint8(node.Value))
	case typedir.Boolean:
		if node.Value {
			l.literal(1)
		} else {
			l.literal(0)
		}
	case typedir.Reference:
		l.emit(instruction{op: loadMemory, data: l.bindings[node.DefKey]})
	case typedir.Add:
		l.binary(add, node.Left, node.Right)
	case typedir.Sub:
		l.binary(sub, node.Left, node.Right)
	default:
		l.booleanValue(expr)
	}
}

func (l *lowerer) literal(value uint8) {
	if value <= 15 {
		l.emit(instruction{op: loadImmediate, immediate: value})
		return
	}
	l.emit(instruction{op: loadMemory, data: l.allocate(value)})
}

// binary preserves the left value while evaluating the right into A.
func (l *lowerer) binary(op opcode, left, right typedir.Expr) {
	l.value(left)
	lhs := l.allocate(0)
	l.emit(instruction{op: store, data: lhs})
	l.value(right)
	rhs := l.allocate(0)
	l.emit(instruction{op: store, data: rhs})
	l.emit(instruction{op: loadMemory, data: lhs})
	l.emit(instruction{op: op, data: rhs})
}

func (l *lowerer) booleanValue(expr typedir.Expr) {
	yes, no, join := l.newLabel(), l.newLabel(), l.newLabel()
	l.condition(expr, yes, no)
	l.begin(yes)
	l.literal(1)
	l.goTo(join)
	l.begin(no)
	l.literal(0)
	l.goTo(join)
	l.begin(join)
}

func (l *lowerer) condition(expr typedir.Expr, yes, no label) {
	switch node := expr.Case().(type) {
	case typedir.And:
		right := l.newLabel()
		l.condition(node.Left, right, no)
		l.begin(right)
		l.condition(node.Right, yes, no)
	case typedir.Not:
		l.condition(node.Operand, no, yes)
	case typedir.Equal:
		l.binary(sub, node.Left, node.Right)
		l.end(terminator{op: jumpZero, taken: yes, otherwise: no})
	case typedir.NotEqual:
		l.binary(sub, node.Left, node.Right)
		l.end(terminator{op: jumpZero, taken: no, otherwise: yes})
	case typedir.Less:
		l.unsignedLess(node.Left, node.Right, yes, no)
	default:
		l.value(expr)
		l.emit(instruction{op: sub, data: l.allocate(0)})
		l.end(terminator{op: jumpZero, taken: no, otherwise: yes})
	}
}

func (l *lowerer) unsignedLess(left, right typedir.Expr, yes, no label) {
	l.binary(sub, left, right)
	// The prototype assumes SUB carry is set when there is no borrow.
	l.end(terminator{op: jumpCarry, taken: no, otherwise: yes})
}
