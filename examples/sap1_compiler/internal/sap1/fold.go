package sap1

import "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/typedir"

func literalByte(expr typedir.Expr) (uint8, bool) {
	switch node := expr.Case().(type) {
	case typedir.Integer:
		return uint8(node.Value), true
	case typedir.Boolean:
		if node.Value {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func foldExpression(expr typedir.Expr) typedir.Expr {
	switch node := expr.Case().(type) {
	case typedir.Add:
		node.Left, node.Right = foldExpression(node.Left), foldExpression(node.Right)
		if left, right, ok := constantOperands(node.Left, node.Right); ok {
			return typedir.NewExprInteger(typedir.Integer{Value: int64(left + right)})
		}
		return typedir.NewExprAdd(node)
	case typedir.Sub:
		node.Left, node.Right = foldExpression(node.Left), foldExpression(node.Right)
		if left, right, ok := constantOperands(node.Left, node.Right); ok {
			return typedir.NewExprInteger(typedir.Integer{Value: int64(left - right)})
		}
		return typedir.NewExprSub(node)
	case typedir.Equal:
		node.Left, node.Right = foldExpression(node.Left), foldExpression(node.Right)
		if left, right, ok := constantOperands(node.Left, node.Right); ok {
			return typedir.NewExprBoolean(typedir.Boolean{Value: left == right})
		}
		return typedir.NewExprEqual(node)
	case typedir.NotEqual:
		node.Left, node.Right = foldExpression(node.Left), foldExpression(node.Right)
		if left, right, ok := constantOperands(node.Left, node.Right); ok {
			return typedir.NewExprBoolean(typedir.Boolean{Value: left != right})
		}
		return typedir.NewExprNotEqual(node)
	case typedir.Less:
		node.Left, node.Right = foldExpression(node.Left), foldExpression(node.Right)
		if left, right, ok := constantOperands(node.Left, node.Right); ok {
			return typedir.NewExprBoolean(typedir.Boolean{Value: left < right})
		}
		return typedir.NewExprLess(node)
	case typedir.And:
		node.Left = foldExpression(node.Left)
		if left, ok := node.Left.Case().(typedir.Boolean); ok {
			if !left.Value {
				return node.Left
			}
			return foldExpression(node.Right)
		}
		node.Right = foldExpression(node.Right)
		if right, ok := node.Right.Case().(typedir.Boolean); ok {
			if right.Value {
				return node.Left
			}
			// The frontend has checked both operands and expressions are pure.
			return node.Right
		}
		return typedir.NewExprAnd(node)
	case typedir.Not:
		node.Operand = foldExpression(node.Operand)
		switch operand := node.Operand.Case().(type) {
		case typedir.Boolean:
			return typedir.NewExprBoolean(typedir.Boolean{Value: !operand.Value})
		case typedir.Not:
			return operand.Operand
		default:
			return typedir.NewExprNot(node)
		}
	default:
		return expr
	}
}

func constantOperands(left, right typedir.Expr) (uint8, uint8, bool) {
	lhs, leftOK := literalByte(left)
	rhs, rightOK := literalByte(right)
	return lhs, rhs, leftOK && rightOK
}
