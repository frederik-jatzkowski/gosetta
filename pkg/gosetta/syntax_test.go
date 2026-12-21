//go:build gosetta

package gosetta

import (
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"slices"
	"strings"
	"testing"
)

type TestFirstToken struct{}
type TestSecondToken struct{}
type TestThirdToken struct{}

func (TestFirstToken) Kind() int  { return 1 }
func (TestSecondToken) Kind() int { return 2 }
func (TestThirdToken) Kind() int  { return 3 }

func TestPrecedenceGroupsTokens(t *testing.T) {
	f := Syntax().SyntaxFactory(nil)
	expr := f.NonTerminal("Expr")
	productions := f.Productions(
		f.Production(expr, "First", f.Term[TestFirstToken]()),
		f.Production(expr, "Second", f.Term[TestSecondToken]()),
		f.Production(expr, "Third", f.Term[TestThirdToken]()),
	)
	low := f.Left(f.Term[TestThirdToken]())
	high := f.Right(f.Term[TestFirstToken](), f.Term[TestSecondToken]())
	spec := f.Spec(expr, productions, f.Precedence(low, high))

	grammar, err := spec.compileGrammar()
	if err != nil {
		t.Fatal(err)
	}
	levels := grammar.Precedence
	if len(levels) != 2 || levels[0].Right || !levels[1].Right ||
		!slices.Equal(levels[0].Names, []string{"TestThirdToken"}) ||
		!slices.Equal(levels[1].Names, []string{"TestFirstToken", "TestSecondToken"}) {
		t.Fatalf("unexpected precedence levels: %#v", levels)
	}
	ctx := stageContext{StageLocation: stageLocation{Package: "syntax", ImportPath: "example.test/syntax"}}
	if _, err := specgen.Render(spec, ctx); err != nil {
		t.Fatal(err)
	}
	spec = f.Spec(expr, productions, f.Precedence(low, high, f.Left(f.Term[TestFirstToken]())))
	if _, err := specgen.Render(spec, ctx); err == nil || !strings.Contains(err.Error(), "duplicate precedence") {
		t.Fatalf("duplicated operator error = %v", err)
	}
}

func TestSyntaxRejectsMultiplePrecedenceBlocks(t *testing.T) {
	f := Syntax().SyntaxFactory(nil)
	spec := f.Spec(f.NonTerminal("Expr"), f.Productions(), f.Precedence(), f.Precedence())
	if _, err := spec.compileGrammar(); err == nil || !strings.Contains(err.Error(), "at most one precedence block") {
		t.Fatalf("multiple precedence block error = %v", err)
	}
}
