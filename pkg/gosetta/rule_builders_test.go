package gosetta

import (
	"reflect"
	"testing"
)

type ruleFixture struct{ Name string }

func (node ruleFixture) UseName() string { return node.Name }

func TestRulesRegisterOnClose(t *testing.T) {
	tokens := NewTokenSpec()
	pattern := tokens.Pattern("First", "a")
	tokens.Pattern("Second", "b").String("Value").EndPattern()
	if len(tokens.rules) != 1 || tokens.rules[0].Name != "Second" {
		t.Fatal(tokens.rules)
	}
	pattern.EndPattern()
	if len(tokens.rules) != 2 || tokens.rules[1].Name != "First" || tokens.rules[1].FieldType != "" {
		t.Fatal(tokens.rules)
	}

	root := NonTerminal("Root")
	syntax := NewSyntaxSpec().Start(root)
	production := syntax.Production(root).As("Empty")
	if len(syntax.rules) != 0 {
		t.Fatal(syntax.rules)
	}
	production.EndProduction()
	if len(syntax.rules) != 1 || len(syntax.rules[0].symbols) != 0 {
		t.Fatal(syntax.rules)
	}

	definitions := NewDefPass(syntax)
	declaration := definitions.Declare[ruleFixture](ruleFixture.UseName).VisibleAfter[ruleFixture]()
	if len(definitions.rules) != 0 {
		t.Fatal(definitions.rules)
	}
	declaration.EndDeclare()
	if len(definitions.rules) != 1 {
		t.Fatal(definitions.rules)
	}
}

func TestAttributeIndexBelongsToItsRule(t *testing.T) {
	pass := NewAttrPass(NewSyntaxSpec()).Attribute[string]("Extra")
	indexed := pass.Rule[ruleFixture]().Use("indexed").IndexBy(ruleFixture.UseName)
	pass.Rule[ruleFixture]().Use("plain").EndRule()
	indexed.EndRule()
	if len(pass.rules) != 2 || pass.rules[0].indexed || !pass.rules[1].indexed {
		t.Fatal(pass.rules)
	}
}

func TestValidationClosesMultipleChecksInOrder(t *testing.T) {
	pass := NewValidationPass(NewSyntaxSpec())
	rule := pass.Rule[ruleFixture]().Check("first").Check("second")
	if len(pass.checks) != 0 {
		t.Fatal(pass.checks)
	}
	rule.EndRule()
	if len(pass.checks) != 2 || pass.checks[0].helper != "first" || pass.checks[1].helper != "second" {
		t.Fatal(pass.checks)
	}
}

func TestLowerSequenceSnapshotAndExplicitItem(t *testing.T) {
	pass := NewLowerPass[struct{}](NewSyntaxSpec(), NewIRSpec())
	sequence := pass.Rule[ruleFixture]().Sequence().Item[string]()
	completed := sequence.EndSequence()
	sequence.Emit(nil)
	if len(pass.rules) != 0 {
		t.Fatal(pass.rules)
	}
	completed.EndRule()
	if len(pass.rules) != 1 || len(pass.rules[0].sequence) != 0 || pass.rules[0].item != reflect.TypeFor[string]() {
		t.Fatal(pass.rules)
	}
}
