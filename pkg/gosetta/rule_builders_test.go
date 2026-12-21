//go:build gosetta

package gosetta

import (
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

type ruleFixture struct{ Name string }

func (node ruleFixture) UseName() string { return node.Name }

func TestFactoriesTakeRulesInArgumentOrder(t *testing.T) {
	tokens := Syntax().TokenFactory(nil)
	first := tokens.Pattern("First", "a")
	second := tokens.Pattern("Second", "b", tokens.String("Value"))
	spec := tokens.Spec(second, first)
	if len(spec.rules) != 2 || spec.rules[0].Name != "Second" || spec.rules[1].FieldType != "" {
		t.Fatal(spec.rules)
	}

	syntax := Syntax().SyntaxFactory(nil)
	root := syntax.NonTerminal("Root")
	ast := syntax.Spec(root, syntax.Productions(syntax.Production(root, "Empty")))
	definitions := Passes().DefinitionFactory(ast)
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
	f := Attributes().PassFactory[string](nil, nil)
	variant := f.For[ruleFixture]()
	plain := variant.Use("plain")
	indexed := plain.IndexBy(ruleFixture.UseName)
	pass := f.Pass(f.Indices(), f.Rules(plain, indexed))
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
	f := Passes().ValidationFactory(nil)
	pass := f.Pass(f.Check(firstRuleCheck), f.Check(secondRuleCheck))
	if len(pass.checks) != 2 ||
		reflect.ValueOf(pass.checks[0].helper).Pointer() != reflect.ValueOf(firstRuleCheck).Pointer() ||
		reflect.ValueOf(pass.checks[1].helper).Pointer() != reflect.ValueOf(secondRuleCheck).Pointer() {
		t.Fatal(pass.checks)
	}
}

func TestLowerSequenceExplicitItem(t *testing.T) {
	f := IR().LoweringFactory[struct{}](nil, nil)
	pass := f.Pass(func(ruleFixture) struct{} { return struct{}{} }, f.For[ruleFixture]().Sequence[string]())
	if len(pass.rules) != 1 || len(pass.rules[0].expr.args) != 0 || pass.rules[0].expr.result != reflect.TypeFor[lean.List[string]]() {
		t.Fatal(pass.rules)
	}
}

type firstAttrIndex struct{}
type secondAttrIndex struct{}

type attrIndexFixture struct {
	stage string
	name  string
}

func (index attrIndexFixture) producerKey() string { return index.stage }
func (index attrIndexFixture) indexInfo() (attrIndex, reflect.Type, string, error) {
	return attrIndex{key: reflect.TypeFor[string]()}, reflect.TypeFor[string](), index.name, nil
}

func computeWithTwoIndices(node ruleFixture, _ secondAttrIndex, _ firstAttrIndex) lean.Result[string, lean.List[string]] {
	return lean.Ok[string, lean.List[string]](node.Name)
}

func TestAttributeComputeIndexArguments(t *testing.T) {
	f := Attributes().PassFactory[string](nil, nil)
	first := f.IndexFrom(attrIndexFixture{"first", "firstAttrIndex"})
	second := f.IndexFrom(attrIndexFixture{"second", "secondAttrIndex"})
	variant := f.For[ruleFixture]()
	pass := f.Pass(f.Indices(first, second), f.Rules(variant.Compute(computeWithTwoIndices, second, first)))
	if err := pass.validateIndices(); err != nil {
		t.Fatal(err)
	}
	pkg := reflect.TypeFor[ruleFixture]().PkgPath()
	ctx := stageContext{
		StageLocation: stageLocation{ImportPath: pkg},
		Dependencies: map[string]stageLocation{
			"first":  {ImportPath: pkg},
			"second": {ImportPath: pkg},
		},
	}
	ctx.Compiler.Diagnostics = reflect.TypeFor[lean.List[string]]()
	renderer := &attrRender{ctx: ctx, imports: map[string]string{}, inputs: map[string]string{}}
	for _, ref := range pass.indices {
		if _, _, _, err := renderer.attributeIndexInput(ref); err != nil {
			t.Fatal(err)
		}
	}
	node := attrVariant{name: "ruleFixture"}
	expr, _, _, err := renderer.ruleExpression(pass, node, pass.rules[0], nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(expr, ",entered.Input1,entered.Input0)") {
		t.Fatalf("unexpected index argument order in %s", expr)
	}
	reversed := variant.Compute(computeWithTwoIndices, first, second).attribute()
	if _, _, _, err := renderer.ruleExpression(pass, node, &reversed, nil); err == nil || !strings.Contains(err.Error(), "index argument 1") {
		t.Fatalf("expected incompatible index argument, got %v", err)
	}
	pass.indices = f.Indices(first)
	if err := pass.validateIndices(); err == nil || !strings.Contains(err.Error(), "undeclared index") {
		t.Fatalf("expected undeclared index, got %v", err)
	}
}
