package parser

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"strconv"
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
	for _, test := range []struct {
		source, stage, message string
		start, end             uint
	}{
		{"", "syntax", "unexpected end of input", 0, 0},
		{"x + ) * )", "syntax", "unexpected RParenToken", 4, 5},
		{"let x: int = 10", "syntax", "unexpected end of input", 15, 15},
		{"let x: int = 10 x", "syntax", "unexpected IdentToken", 16, 17},
		{"x + @ )", "lex", "", 4, 5},
		{"9223372036854775808", "lex", "", 0, 19},
	} {
		result := Parse(lean.ByteArrayFromBytes([]byte(test.source)))
		failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
		if !result.IsErr() || result.Value().IsSome() || failure.Stage != test.stage ||
			(test.message != "" && failure.Message != test.message) || failure.Span.UnwrapOr(build.SourceSpan{}) != (build.SourceSpan{Start: test.start, End: test.end}) {
			t.Errorf("parse %q failure = %#v, want %+v", test.source, failure, test)
		}
	}
}

func TestSpans(t *testing.T) {
	const source = " let x: int =  (1 +  2) ;\n x * (3)  "
	program := parseProgram(t, source)
	first := program.Statements.Case().(syntax.MoreStatements)
	let := first.Head.Case().(syntax.LetStmt)
	group := let.Init.Case().(syntax.GroupExpr)
	product := program.Final.Case().(syntax.MulExpr)
	for _, test := range []struct {
		name string
		span lean.Option[build.SourceSpan]
		want string
	}{
		{"program", program.UseSpan(), "let x: int =  (1 +  2) ;\n x * (3)"},
		// The empty tail does not extend the list to the next token.
		{"statements", first.Span, "let x: int =  (1 +  2) ;"},
		{"let", let.Span, "let x: int =  (1 +  2) ;"},
		{"group", group.Span, "(1 +  2)"},
		{"sum", group.Inner.Case().(syntax.AddExpr).Span, "1 +  2"},
		{"product", product.Span, "x * (3)"},
		{"variable", product.Left.Case().(syntax.VarExpr).Span, "x"},
	} {
		span := test.span.UnwrapOr(build.SourceSpan{})
		if got := source[span.Start:span.End]; !test.span.IsSome() || got != test.want {
			t.Errorf("%s covers %q, want %q", test.name, got, test.want)
		}
	}
	// An empty production starts at the next token.
	empty := first.Tail.Case().(syntax.EmptyStatements).Span
	if want := (build.SourceSpan{Start: 27, End: 27}); empty.UnwrapOr(build.SourceSpan{}) != want {
		t.Errorf("empty tail has span %+v, want %+v", empty, want)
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
