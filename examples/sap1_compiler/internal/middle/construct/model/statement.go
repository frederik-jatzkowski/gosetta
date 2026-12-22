package constructmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

func visitStatement(s State, item Statement) State {
	if !s.Open.Active {
		return s
	}
	site := item.Site
	switch node := item.Node.Case().(type) {
	case sitesmodel.Let:
		return bindStatement(s, site, node.DefKey.ID, node.Value, true)
	case sitesmodel.Assign:
		return bindStatement(s, site, node.DefKey.ID, node.Value, false)
	case sitesmodel.Print:
		task := Print{Value: expressionRegister(node.Value, site+1)}
		return s.push(NewTaskPrint(task)).evaluate(node.Value, site+1)
	case sitesmodel.If:
		return s.push(NewTaskStartIf(StartIf{Node: node, Site: site})).evaluate(node.Condition, site+1)
	case sitesmodel.While:
		return startLoop(s, site, node)
	case sitesmodel.Return:
		return s.close(ssa.MakeHalt())
	}
	return s
}

func bindStatement(s State, site uint64, key uint32, expr sitesmodel.Expr, declare bool) State {
	task := Bind{Key: key, Source: expressionRegister(expr, site+1), Site: site, Declare: declare}
	return s.push(NewTaskBind(task)).evaluate(expr, site+1)
}

func startIf(s State, item StartIf) State {
	yes, no := blockKey(item.Site, 1), blockKey(item.Site, 2)
	condition := expressionRegister(item.Node.Condition, item.Site+1)
	branched := s.close(ssa.MakeBranch(condition, emptyEdge(yes), emptyEdge(no)))
	task := FinishThen{Node: item.Node, Site: item.Site, Base: s.Env}
	next := branched.begin(yes, lean.List[ssa.Parameter]{}).push(NewTaskFinishThen(task))
	return schedule(next, item.Node.Then, item.Site+1+sitesmodel.ExprWidth(item.Node.Condition))
}

func jumpIfOpen(s State, target uint64, keys lean.List[uint32]) State {
	if !s.Open.Active {
		return s
	}
	return s.close(ssa.MakeJump(edge(target, keys, s.Env)))
}

func finishThen(s State, item FinishThen) State {
	task := FinishIf{Site: item.Site, Base: item.Base, ThenContinues: s.Open.Active}
	closed := jumpIfOpen(s, blockKey(item.Site, 3), item.Base.Keys)
	next := closed.withEnv(item.Base).begin(blockKey(item.Site, 2), lean.List[ssa.Parameter]{}).push(NewTaskFinishIf(task))
	start := item.Site + 1 + sitesmodel.ExprWidth(item.Node.Condition) + sitesmodel.StatementsWidth(item.Node.Then)
	return schedule(next, item.Node.Else, start)
}

func finishIf(s State, item FinishIf) State {
	if !s.Open.Active && !item.ThenContinues {
		return s
	}
	join := blockKey(item.Site, 3)
	params := joinEnvironment(item.Base, item.Site, 2)
	return jumpIfOpen(s, join, item.Base.Keys).withEnv(params.Env).begin(join, params.Parameters)
}

func startLoop(s State, site uint64, node sitesmodel.While) State {
	id := blockKey(site, 1)
	header := joinEnvironment(s.Env, site, 3)
	next := s.close(ssa.MakeJump(edge(id, s.Env.Keys, s.Env))).begin(id, header.Parameters).withEnv(header.Env)
	task := TestLoop{Node: node, Site: site, Header: header.Env}
	return next.push(NewTaskTestLoop(task)).evaluate(node.Condition, site+1)
}

func testLoop(s State, item TestLoop) State {
	body, done := blockKey(item.Site, 2), blockKey(item.Site, 3)
	condition := expressionRegister(item.Node.Condition, item.Site+1)
	branched := s.close(ssa.MakeBranch(condition, emptyEdge(body), emptyEdge(done)))
	task := FinishLoop{Site: item.Site, Header: item.Header}
	next := branched.begin(body, lean.List[ssa.Parameter]{}).push(NewTaskFinishLoop(task))
	return schedule(next, item.Node.Body, item.Site+1+sitesmodel.ExprWidth(item.Node.Condition))
}

func finishLoop(s State, item FinishLoop) State {
	closed := jumpIfOpen(s, blockKey(item.Site, 1), item.Header.Keys)
	return closed.withEnv(item.Header).begin(blockKey(item.Site, 3), lean.List[ssa.Parameter]{})
}
