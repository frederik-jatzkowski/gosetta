package project_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

func TestProjection(t *testing.T) {
	x, y, z := key(0), key(1), key(2)
	refs := inferredmodel.NewExprAddExpr(inferredmodel.AddExpr{Left: ref(x), Right: ref(y)})
	repeated := inferredmodel.NewExprMulExpr(inferredmodel.MulExpr{Left: refs, Right: ref(x)})
	group := inferredmodel.NewExprGroupExpr(inferredmodel.GroupExpr{Inner: ref(z)})
	tree := program(group, binding(x, inferredmodel.Expr{}), binding(y, ref(x)), binding(z, repeated))

	graph, err := project.Run(tree)
	if err != nil {
		t.Fatal(err)
	}
	vertices := []defgraph.Binding{{DefKey: x}, {DefKey: y}, {DefKey: z}}
	edges := []defgraph.ReadsEdge{{From: y, To: x}, {From: z, To: x}, {From: z, To: y}, {From: z, To: x}}
	if !slices.Equal(graph.Bindings(), vertices) || !slices.Equal(graph.Reads(), edges) ||
		!slices.Equal(graph.ResultUses(), []symbolsmodel.Key{z}) {
		t.Fatalf("unexpected graph: vertices %v, edges %v, roots %v", graph.Bindings(), graph.Reads(), graph.ResultUses())
	}
}

func TestProjectionLinking(t *testing.T) {
	x, y := key(0), key(1)
	literal := inferredmodel.Expr{}
	for _, test := range []struct {
		name string
		tree inferredmodel.Program
		err  string
	}{
		{"constant", program(literal), ""},
		{"forward edge", program(literal, binding(x, ref(y)), binding(y, literal)), ""},
		{"unknown endpoint", program(literal, binding(x, ref(y))), "Reads target key"},
		{"unknown root", program(ref(x)), "ResultUses root key"},
		{"duplicate binding", program(literal, binding(x, literal), binding(x, literal)), "duplicate Binding key"},
	} {
		t.Run(test.name, func(t *testing.T) {
			graph, err := project.Run(test.tree)
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("got %v, want error containing %q", err, test.err)
				}
				if len(graph.Bindings())+len(graph.Reads())+len(graph.ResultUses()) != 0 {
					t.Fatal("returned a partial graph")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if test.name == "constant" && len(graph.Bindings())+len(graph.Reads())+len(graph.ResultUses()) != 0 {
				t.Fatal("constant expression produced graph entries")
			}
			if test.name == "forward edge" && !slices.Equal(graph.Reads(), []defgraph.ReadsEdge{{From: x, To: y}}) {
				t.Fatalf("forward edges = %v", graph.Reads())
			}
		})
	}
}

func key(id uint32) symbolsmodel.Key { return symbolsmodel.Key{ID: id} }

func ref(key symbolsmodel.Key) inferredmodel.Expr {
	return inferredmodel.NewExprVarExpr(inferredmodel.VarExpr{DefKey: key})
}

func binding(key symbolsmodel.Key, init inferredmodel.Expr) inferredmodel.Stmt {
	return inferredmodel.NewStmtLetStmt(inferredmodel.LetStmt{DefKey: key, Init: init})
}

func program(final inferredmodel.Expr, stmts ...inferredmodel.Stmt) inferredmodel.Program {
	var list inferredmodel.Statements
	for i := len(stmts) - 1; i >= 0; i-- {
		list = inferredmodel.NewStatementsMoreStatements(inferredmodel.MoreStatements{Head: stmts[i], Tail: list})
	}
	return inferredmodel.NewProgramProgramNode(inferredmodel.ProgramNode{Statements: list, Final: final})
}
