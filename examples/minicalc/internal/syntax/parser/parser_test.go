package parser

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"strconv"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
)

func TestMiniCalcProgram(t *testing.T) {
	program := parseProgram(t, "let x: int = 10; let y: int = x + 20; y * 2")
	var declarations []syntax.LetStmt
	for rest := program.Statements; ; {
		node, ok := rest.Case().(syntax.MoreStatements)
		if !ok {
			if _, empty := rest.Case().(syntax.EmptyStatements); !empty {
				t.Fatalf("unexpected statement sequence tail %T", rest.Case())
			}
			break
		}
		declarations = append(declarations, node.Head.Case().(syntax.LetStmt))
		rest = node.Tail
	}
	if len(declarations) != 2 || declarations[0].Name != "x" || declarations[0].TypeName != "int" || declarations[1].Name != "y" {
		t.Fatalf("unexpected declarations: %#v", declarations)
	}
	if got := expression(t, declarations[0].Init); got != "10" {
		t.Errorf("first initializer = %s", got)
	}
	if got := expression(t, declarations[1].Init); got != "(x+20)" {
		t.Errorf("second initializer = %s", got)
	}
	if got := expression(t, program.Final); got != "(y*2)" {
		t.Errorf("program result = %s", got)
	}
}

func TestEmptyStatements(t *testing.T) {
	program := parseProgram(t, "7")
	if _, ok := program.Statements.Case().(syntax.EmptyStatements); !ok {
		t.Fatalf("statement sequence = %T, want EmptyStatements", program.Statements.Case())
	}
	if _, ok := (syntax.Statements{}).Case().(syntax.EmptyStatements); !ok {
		t.Fatal("Statements zero value must be EmptyStatements")
	}
}

func TestPrecedenceAndGrouping(t *testing.T) {
	for _, test := range []struct{ source, want string }{
		{"let x: int = 10; x + 2 * 3", "(x+(2*3))"},
		{"(1 + 2) * 3", "(group((1+2))*3)"},
		{"1 + 2 + 3", "((1+2)+3)"},
		{"(7)", "group(7)"},
	} {
		program := parseProgram(t, test.source)
		if got := expression(t, program.Final); got != test.want {
			t.Errorf("parse %q = %s, want %s", test.source, got, test.want)
		}
	}
}

func TestParseStopsOnFailure(t *testing.T) {
	for _, test := range []struct{ source, stage, message string }{
		{"", "syntax", "token 0: unexpected end of input"},
		{"x + ) * )", "syntax", "token 2: unexpected RParenToken"},
		{"let x: int = 10", "syntax", "end of input"},
		{"let x: int = 10 x", "syntax", "unexpected IdentToken"},
		{"x + @ )", "lex", "byte 4"},
		{"9223372036854775808", "lex", "byte 0"},
	} {
		result := Parse(lean.ByteArrayFromBytes([]byte(test.source)))
		failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
		if !result.IsErr() || result.Value().IsSome() || failure.Stage != test.stage || !strings.Contains(failure.Message, test.message) {
			t.Errorf("parse %q failure = %#v, want %s containing %q", test.source, failure, test.stage, test.message)
		}
	}
}

func parseProgram(t *testing.T, src string) syntax.ProgramNode {
	t.Helper()
	result := Parse(lean.ByteArrayFromBytes([]byte(src)))
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	return result.Value().UnwrapOr(syntax.Program{}).Case().(syntax.ProgramNode)
}

func expression(t *testing.T, expr syntax.Expr) string {
	t.Helper()
	switch node := expr.Case().(type) {
	case syntax.IntLit:
		return string(strconv.AppendInt(nil, node.Value, 10))
	case syntax.VarExpr:
		return node.Name
	case syntax.AddExpr:
		return "(" + expression(t, node.Left) + "+" + expression(t, node.Right) + ")"
	case syntax.MulExpr:
		return "(" + expression(t, node.Left) + "*" + expression(t, node.Right) + ")"
	case syntax.GroupExpr:
		return "group(" + expression(t, node.Inner) + ")"
	default:
		t.Fatalf("unexpected expression %T", node)
		return ""
	}
}
