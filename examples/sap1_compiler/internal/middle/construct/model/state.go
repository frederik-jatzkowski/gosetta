package constructmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

type Context struct{}

type Environment struct {
	Keys   lean.List[uint32]
	Values lean.OrderedMap[uint32, ssa.Register]
}

type OpenBlock struct {
	ID         uint
	Parameters lean.List[ssa.Parameter]
	Reversed   lean.List[ssa.Instruction]
	Active     bool
}

type State struct {
	Tasks  lean.Array[Task]
	Blocks lean.List[ssa.Block]
	Open   OpenBlock
	Env    Environment
}

func (s State) withTasks(value lean.Array[Task]) State {
	return State{Tasks: value, Blocks: s.Blocks, Open: s.Open, Env: s.Env}
}

func (s State) withBlocks(value lean.List[ssa.Block]) State {
	return State{Tasks: s.Tasks, Blocks: value, Open: s.Open, Env: s.Env}
}

func (s State) withOpen(value OpenBlock) State {
	return State{Tasks: s.Tasks, Blocks: s.Blocks, Open: value, Env: s.Env}
}

func (s State) withEnv(value Environment) State {
	return State{Tasks: s.Tasks, Blocks: s.Blocks, Open: s.Open, Env: value}
}

func (s State) push(task Task) State { return s.withTasks(s.Tasks.Push(task)) }

func (s State) emit(inst ssa.Instruction) State {
	block := s.Open
	return s.withOpen(OpenBlock{ID: block.ID, Parameters: block.Parameters, Reversed: lean.Cons(inst, block.Reversed), Active: true})
}

func (s State) begin(id uint, params lean.List[ssa.Parameter]) State {
	return s.withOpen(OpenBlock{ID: id, Parameters: params, Reversed: lean.List[ssa.Instruction]{}, Active: true})
}

func (s State) close(end ssa.End) State {
	block := s.Open
	code := lean.FoldList(block.Reversed, lean.List[ssa.Instruction]{}, prependInstruction)
	finished := ssa.MakeBlock(block.ID, block.Parameters, code, end)
	return s.withBlocks(lean.Cons(finished, s.Blocks)).withOpen(OpenBlock{
		ID: block.ID, Parameters: block.Parameters, Reversed: block.Reversed, Active: false,
	})
}

func prependInstruction(item ssa.Instruction, tail lean.List[ssa.Instruction]) lean.List[ssa.Instruction] {
	return lean.Cons(item, tail)
}

func prependBlock(item ssa.Block, tail lean.List[ssa.Block]) lean.List[ssa.Block] {
	return lean.Cons(item, tail)
}

func (env Environment) bind(key uint32, value ssa.Register, declare bool) Environment {
	values := env.Values.Insert(key, value)
	if declare {
		return Environment{Keys: lean.Cons(key, env.Keys), Values: values}
	}
	return Environment{Keys: env.Keys, Values: values}
}

type ParameterBuild struct {
	Site       uint
	Role       uint
	Env        Environment
	Parameters lean.List[ssa.Parameter]
}

func addParameter(key uint32, state ParameterBuild) ParameterBuild {
	previous := state.Env.Values.Find(key).UnwrapOr(ssa.Register{Site: 0, Role: 0, Binding: 0, Type: typedir.U8})
	param := ssa.Register{Site: state.Site, Role: state.Role, Binding: key, Type: previous.Type}
	return ParameterBuild{Site: state.Site, Role: state.Role, Env: state.Env.bind(key, param, false),
		Parameters: lean.Cons(ssa.MakeParameter(param), state.Parameters)}
}

func joinEnvironment(env Environment, site, role uint) ParameterBuild {
	return lean.FoldList(env.Keys, ParameterBuild{Site: site, Role: role, Env: env, Parameters: lean.List[ssa.Parameter]{}}, addParameter)
}

type ArgumentBuild struct {
	Env  Environment
	Args lean.List[ssa.Parameter]
}

func addArgument(key uint32, state ArgumentBuild) ArgumentBuild {
	value := state.Env.Values.Find(key).UnwrapOr(ssa.Register{Site: 0, Role: 0, Binding: 0, Type: typedir.U8})
	return ArgumentBuild{Env: state.Env, Args: lean.Cons(ssa.MakeParameter(value), state.Args)}
}

func edge(target uint, keys lean.List[uint32], env Environment) ssa.Edge {
	args := lean.FoldList(keys, ArgumentBuild{Env: env, Args: lean.List[ssa.Parameter]{}}, addArgument)
	return ssa.MakeEdge(target, args.Args)
}

func emptyEdge(target uint) ssa.Edge {
	return ssa.MakeEdge(target, lean.List[ssa.Parameter]{})
}

// Eight labels at each source occurrence leave room for every control role.
func blockKey(site, role uint) uint {
	twice := site + site
	four := twice + twice
	return four + four + role
}

func emptyEnvironment() Environment {
	return Environment{Keys: lean.List[uint32]{}, Values: lean.OrderedMap[uint32, ssa.Register]{}}
}

func failed(code, message string) lean.Result[ssa.Program, build.Diagnostics] {
	d := build.NewDiagnostic("ssa", code, message, lean.None[build.SourceSpan]())
	return lean.Err[ssa.Program](lean.Cons(d, build.Diagnostics{}))
}

//golean:export
func InitialContext(_ sitesmodel.Program) Context { return Context{} }

//golean:export
func Unreachable(_ Context) lean.Result[ssa.Program, build.Diagnostics] {
	return failed("ssa.unreachable_rule", "the whole-program SSA rule owns the traversal")
}

//golean:export
func LowerProgram(_ Context, program sitesmodel.Program) lean.Result[ssa.Program, build.Diagnostics] {
	initial := State{Tasks: lean.Array[Task]{}, Blocks: lean.List[ssa.Block]{},
		Open: OpenBlock{ID: 0, Parameters: lean.List[ssa.Parameter]{}, Reversed: lean.List[ssa.Instruction]{}, Active: true},
		Env:  emptyEnvironment()}
	// Each source occurrence schedules one visit and at most three follow-up
	// tasks. Eight steps per occurrence leave room for all continuations.
	fuel := blockKey(program.Width, 0)
	scheduled := schedule(initial, program.Statements, 1)
	result := lean.FoldNUntil(fuel, scheduled, step).State
	if result.Tasks.Size() != 0 {
		return failed("ssa.incomplete", "SSA traversal exceeded its structural step bound")
	}
	return finishProgram(result)
}

func finishProgram(s State) lean.Result[ssa.Program, build.Diagnostics] {
	if s.Open.Active {
		return completed(s.close(ssa.MakeHalt()))
	}
	return completed(s)
}

func completed(s State) lean.Result[ssa.Program, build.Diagnostics] {
	blocks := lean.FoldList(s.Blocks, lean.List[ssa.Block]{}, prependBlock)
	return lean.Ok[ssa.Program, build.Diagnostics](ssa.MakeProgram(blocks))
}
