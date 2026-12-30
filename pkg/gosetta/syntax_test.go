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

type TestValueToken struct{ Value string }

func (TestValueToken) Kind() int { return 4 }

func TestSyntaxRejectsInvalidLists(t *testing.T) {
	f := Syntax().SyntaxFactory(nil)
	root, item, empty := f.NonTerminal("Root"), f.NonTerminal("Item"), f.NonTerminal("Empty")
	first, second := f.Term[TestFirstToken](), f.Term[TestSecondToken]()
	for _, test := range []struct {
		name    string
		symbols []productionSymbol
		want    string
	}{
		{"bound delimiter", []productionSymbol{f.List(item, "Items").DelimitedBy(f.Payload[TestValueToken]("Value"))}, "Test.Items: a delimiter cannot bind field Value"},
		{"empty delimiter", []productionSymbol{f.List(item, "Items").DelimitedBy(f.NonTerm(empty))}, "list of Item delimited by Empty: the delimiter can match empty input"},
		{"undefined element", []productionSymbol{f.List(f.NonTerminal("Missing"), "Items")}, `undefined nonterminal "Missing"`},
		{"undefined delimiter", []productionSymbol{f.List(item, "Items").DelimitedBy(f.NonTerm(f.NonTerminal("Missing")))}, `undefined nonterminal "Missing"`},
		{"list before its element", []productionSymbol{f.List(item, "Items"), f.Child(item, "Last")}, "list of Item"},
		{"trailing delimiter before the same token", []productionSymbol{f.List(item, "Items").DelimitedBy(second).AllowTrailing(), second}, "conflict"},
		{"optional before the same sort", []productionSymbol{f.Optional(item, "Maybe"), f.Child(item, "Last")}, "optional Item"},
		{"duplicate field", []productionSymbol{f.List(item, "Items"), second, f.Optional(item, "Items")}, "Items"},
	} {
		t.Run(test.name, func(t *testing.T) {
			spec := f.Spec(root, f.Productions(
				f.Production(root, "Test", test.symbols...),
				f.Production(item, "ItemNode", first),
				f.Production(empty, "EmptyNode"),
			))
			_, err := specgen.Render(spec, stageContext{StageLocation: stageLocation{Package: "syntax", ImportPath: "example.test/syntax"}})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}

// Productions with a common prefix share the rules of equal lists.
func TestSyntaxSharesEqualLists(t *testing.T) {
	f := Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	comma := f.Term[TestSecondToken]()
	spec := f.Spec(root, f.Productions(
		f.Production(root, "Plain", f.List(item, "Items").DelimitedBy(comma)),
		f.Production(root, "Ended", f.List(item, "Items").DelimitedBy(comma), f.Term[TestThirdToken]()),
		f.Production(root, "Filled", f.Term[TestValueToken](), f.NonEmptyList(item, "Items").DelimitedBy(comma).AllowTrailing()),
		f.Production(item, "ItemNode", f.Term[TestFirstToken]()),
	))
	if _, err := specgen.Render(spec, stageContext{StageLocation: stageLocation{Package: "syntax", ImportPath: "example.test/syntax"}}); err != nil {
		t.Fatal(err)
	}
}
