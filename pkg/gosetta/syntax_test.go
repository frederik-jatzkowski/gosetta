package gosetta

import (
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

func TestSamePrecedenceJoinsLatestLevel(t *testing.T) {
	expr := NonTerminal("Expr")
	spec := NewSyntaxSpec().Start(expr).Production(expr).Term[TestFirstToken]().As("First").EndProduction().
		Production(expr).Term[TestSecondToken]().As("Second").EndProduction().
		Production(expr).Term[TestThirdToken]().As("Third").EndProduction().Left[TestThirdToken]().Right[TestFirstToken]().SamePrecedence[TestSecondToken]()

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
	ctx := StageContext{StageLocation: StageLocation{Package: "syntax", ImportPath: "example.test/syntax"}}
	if _, err := spec.AST().Generate(ctx); err != nil {
		t.Fatal(err)
	}
	spec.SamePrecedence[TestFirstToken]()
	if _, err := spec.AST().Generate(ctx); err == nil || !strings.Contains(err.Error(), "duplicate precedence") {
		t.Fatalf("duplicated operator error = %v", err)
	}
}

func TestSamePrecedenceRequiresEarlierLevel(t *testing.T) {
	spec := NewSyntaxSpec().SamePrecedence[TestFirstToken]().Left[TestSecondToken]()
	if _, err := spec.compileGrammar(); err == nil || !strings.Contains(err.Error(), "requires a preceding Left or Right level") {
		t.Fatalf("missing precedence level error = %v", err)
	}
}
