//go:build gosetta

package gosetta

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

type ruleFixture struct{ Name string }

func (node ruleFixture) UseName() string { return node.Name }

func TestFactoriesTakeRulesInArgumentOrder(t *testing.T) {
	tokens := NewTokenFactory(nil)
	first := tokens.Pattern("First", "a")
	second := tokens.Pattern("Second", "b", tokens.String("Value"))
	spec := tokens.Spec(second, first)
	if len(spec.rules) != 2 || spec.rules[0].Name != "Second" || spec.rules[1].FieldType != "" {
		t.Fatal(spec.rules)
	}

	syntax := NewSyntaxFactory(nil)
	root := syntax.NonTerminal("Root")
	ast := syntax.Spec(root, syntax.Productions(syntax.Production(root, "Empty")))
	definitions := NewDefPassFactory(ast)
	declaration := definitions.Declare(ruleFixture.UseName, definitions.VisibleAfter[ruleFixture]())
	pass := definitions.Pass(definitions.Declarations(declaration), definitions.Scopes(definitions.IndependentScope[ruleFixture]()))
	if len(pass.rules) != 1 || !pass.scopes[reflect.TypeFor[ruleFixture]()] {
		t.Fatal(pass.rules, pass.scopes)
	}
	if invalid := definitions.Pass(definitions.Declarations(), definitions.Scopes(), definitions.Scopes()); invalid.err == nil {
		t.Fatal("expected multiple scopes blocks to fail")
	}
}

func TestAttributeIndexBelongsToItsRule(t *testing.T) {
	f := NewAttrPassFactory[string](nil, "Extra")
	variant := f.For[ruleFixture]()
	plain := variant.Use("plain")
	indexed := plain.IndexBy(ruleFixture.UseName)
	pass := f.Pass(plain, indexed)
	if len(pass.rules) != 2 || pass.rules[0].indexed || !pass.rules[1].indexed {
		t.Fatal(pass.rules)
	}
}

func firstRuleCheck(ruleFixture) lean.Result[bool, lean.List[string]] {
	return lean.Ok[bool, lean.List[string]](true)
}

func secondRuleCheck(ruleFixture) lean.Result[bool, lean.List[string]] {
	return lean.Ok[bool, lean.List[string]](false)
}

func TestValidationKeepsCheckOrder(t *testing.T) {
	f := NewValidationPassFactory(nil)
	pass := f.Pass(f.Check(firstRuleCheck), f.Check(secondRuleCheck))
	if len(pass.checks) != 2 ||
		reflect.ValueOf(pass.checks[0].helper).Pointer() != reflect.ValueOf(firstRuleCheck).Pointer() ||
		reflect.ValueOf(pass.checks[1].helper).Pointer() != reflect.ValueOf(secondRuleCheck).Pointer() {
		t.Fatal(pass.checks)
	}
}

func TestLowerSequenceExplicitItem(t *testing.T) {
	f := NewLowerPassFactory[struct{}](nil, nil)
	pass := f.Pass(func(ruleFixture) struct{} { return struct{}{} }, f.For[ruleFixture]().Sequence[string]())
	if len(pass.rules) != 1 || len(pass.rules[0].expr.args) != 0 || pass.rules[0].expr.result != reflect.TypeFor[lean.List[string]]() {
		t.Fatal(pass.rules)
	}
}
