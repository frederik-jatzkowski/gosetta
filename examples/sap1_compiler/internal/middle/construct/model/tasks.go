//golean:generate:enum Task { NoTask default, Statement, Expression, Bind, Print, Binary, Not, StartIf, FinishThen, FinishIf, TestLoop, FinishLoop, StartAnd, FinishAnd }
package constructmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type NoTask struct{}
type Statement struct {
	Node sitesmodel.Stmt
	Site uint64
}
type Expression struct {
	Node sitesmodel.Expr
	Site uint64
}
type Bind struct {
	Key     uint32
	Source  ssa.Register
	Site    uint64
	Declare bool
}
type Print struct{ Value ssa.Register }
type Binary struct {
	Result, Left, Right ssa.Register
	Operator            ssa.Operator
}
type Not struct{ Result, Operand ssa.Register }
type StartIf struct {
	Node sitesmodel.If
	Site uint64
}
type FinishThen struct {
	Node sitesmodel.If
	Site uint64
	Base Environment
}
type FinishIf struct {
	Site          uint64
	Base          Environment
	ThenContinues bool
}
type TestLoop struct {
	Node   sitesmodel.While
	Site   uint64
	Header Environment
}
type FinishLoop struct {
	Site   uint64
	Header Environment
}
type StartAnd struct {
	Right     sitesmodel.Expr
	RightSite uint64
	Site      uint64
	Left      ssa.Register
}
type FinishAnd struct {
	Site  uint64
	Right ssa.Register
}

type Schedule struct {
	Site     uint64
	Reversed lean.List[Task]
}

func scheduleStatement(stmt sitesmodel.Stmt, state Schedule) Schedule {
	item := NewTaskStatement(Statement{Node: stmt, Site: state.Site})
	return Schedule{Site: state.Site + sitesmodel.StmtWidth(stmt), Reversed: lean.Cons(item, state.Reversed)}
}

func pushTask(task Task, stack lean.Array[Task]) lean.Array[Task] { return stack.Push(task) }

func schedule(s State, body lean.List[sitesmodel.Stmt], site uint64) State {
	list := lean.FoldList(body, Schedule{Site: site, Reversed: lean.List[Task]{}}, scheduleStatement)
	return s.withTasks(lean.FoldList(list.Reversed, s.Tasks, pushTask))
}

func (s State) evaluate(expr sitesmodel.Expr, site uint64) State {
	return s.push(NewTaskExpression(Expression{Node: expr, Site: site}))
}

//golean:termination:by fuel.toNat
func runTasks(fuel uint64, s State) State {
	if fuel > 0 && s.Tasks.Size() > 0 {
		task := s.Tasks.Get(s.Tasks.Size() - 1).UnwrapOr(Task{})
		next := perform(s.withTasks(s.Tasks.Pop()), task)
		return runTasks(fuel-1, next)
	}
	return s
}

func perform(s State, task Task) State {
	switch item := task.Case().(type) {
	case NoTask:
		return s
	case Statement:
		return visitStatement(s, item)
	case Expression:
		return visitExpression(s, item)
	case Bind:
		result := register(item.Site, item.Source.Type)
		return s.emit(ssa.MakeCopy(result, item.Source)).withEnv(s.Env.bind(item.Key, result, item.Declare))
	case Print:
		return s.emit(ssa.MakeOutput(item.Value))
	case Binary:
		return s.emit(ssa.MakeBinary(item.Result, item.Operator, item.Left, item.Right))
	case Not:
		return s.emit(ssa.MakeNot(item.Result, item.Operand))
	case StartIf:
		return startIf(s, item)
	case FinishThen:
		return finishThen(s, item)
	case FinishIf:
		return finishIf(s, item)
	case TestLoop:
		return testLoop(s, item)
	case FinishLoop:
		return finishLoop(s, item)
	case StartAnd:
		return startAnd(s, item)
	case FinishAnd:
		return finishAnd(s, item)
	}
	return s
}
