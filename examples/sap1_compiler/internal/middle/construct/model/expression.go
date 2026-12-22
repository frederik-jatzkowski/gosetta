package constructmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func register(site uint64, t typedir.Type) ssa.Register {
	return ssa.Register{Site: site, Role: 0, Binding: 0, Type: t}
}

func expressionRegister(expr sitesmodel.Expr, site uint64) ssa.Register {
	switch node := expr.Case().(type) {
	case sitesmodel.Reference:
		return register(site, node.Type)
	case sitesmodel.Integer:
		return register(site, typedir.U8)
	case sitesmodel.Add:
		return register(site, typedir.U8)
	case sitesmodel.Sub:
		return register(site, typedir.U8)
	case sitesmodel.Boolean:
		return register(site, typedir.Bool)
	case sitesmodel.Equal:
		return register(site, typedir.Bool)
	case sitesmodel.NotEqual:
		return register(site, typedir.Bool)
	case sitesmodel.Less:
		return register(site, typedir.Bool)
	case sitesmodel.And:
		return register(site, typedir.Bool)
	case sitesmodel.Not:
		return register(site, typedir.Bool)
	}
	return register(site, typedir.U8)
}

func visitExpression(s State, item Expression) State {
	site := item.Site
	result := expressionRegister(item.Node, site)
	switch node := item.Node.Case().(type) {
	case sitesmodel.Integer:
		return s.emit(ssa.MakeLiteral(result, node.Value))
	case sitesmodel.Boolean:
		if node.Value {
			return s.emit(ssa.MakeLiteral(result, 1))
		}
		return s.emit(ssa.MakeLiteral(result, 0))
	case sitesmodel.Reference:
		source := s.Env.Values.Find(node.DefKey.ID).UnwrapOr(result)
		return s.emit(ssa.MakeCopy(result, source))
	case sitesmodel.Add:
		return binary(s, result, ssa.Add, node.Left, node.Right)
	case sitesmodel.Sub:
		return binary(s, result, ssa.Sub, node.Left, node.Right)
	case sitesmodel.Equal:
		return binary(s, result, ssa.Equal, node.Left, node.Right)
	case sitesmodel.NotEqual:
		return binary(s, result, ssa.NotEqual, node.Left, node.Right)
	case sitesmodel.Less:
		return binary(s, result, ssa.Less, node.Left, node.Right)
	case sitesmodel.Not:
		task := Not{Result: result, Operand: expressionRegister(node.Operand, site+1)}
		return s.push(NewTaskNot(task)).evaluate(node.Operand, site+1)
	case sitesmodel.And:
		task := StartAnd{Right: node.Right, RightSite: site + 1 + sitesmodel.ExprWidth(node.Left),
			Site: site, Left: expressionRegister(node.Left, site+1)}
		return s.push(NewTaskStartAnd(task)).evaluate(node.Left, site+1)
	}
	return s
}

func binary(s State, result ssa.Register, op ssa.Operator, left, right sitesmodel.Expr) State {
	leftSite := result.Site + 1
	rightSite := leftSite + sitesmodel.ExprWidth(left)
	task := Binary{Result: result, Operator: op, Left: expressionRegister(left, leftSite), Right: expressionRegister(right, rightSite)}
	return s.push(NewTaskBinary(task)).evaluate(right, rightSite).evaluate(left, leftSite)
}

func startAnd(s State, item StartAnd) State {
	rhs, no, join := blockKey(item.Site, 1), blockKey(item.Site, 2), blockKey(item.Site, 3)
	falseValue := ssa.Register{Site: item.Site, Role: 1, Binding: 0, Type: typedir.Bool}
	empty := lean.List[ssa.Parameter]{}
	branched := s.close(ssa.MakeBranch(item.Left, emptyEdge(rhs), emptyEdge(no)))
	falseBlock := branched.begin(no, empty).emit(ssa.MakeLiteral(falseValue, 0))
	done := falseBlock.close(ssa.MakeJump(ssa.MakeEdge(join, lean.Cons(ssa.MakeParameter(falseValue), empty))))
	task := FinishAnd{Site: item.Site, Right: expressionRegister(item.Right, item.RightSite)}
	return done.begin(rhs, empty).push(NewTaskFinishAnd(task)).evaluate(item.Right, item.RightSite)
}

func finishAnd(s State, item FinishAnd) State {
	join := blockKey(item.Site, 3)
	empty := lean.List[ssa.Parameter]{}
	edge := ssa.MakeEdge(join, lean.Cons(ssa.MakeParameter(item.Right), empty))
	result := ssa.MakeParameter(register(item.Site, typedir.Bool))
	return s.close(ssa.MakeJump(edge)).begin(join, lean.Cons(result, empty))
}
