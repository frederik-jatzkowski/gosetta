package generator

import (
	"go/constant"
	"slices"
	"strings"
	"testing"
)

const ruleFixtures = testModule + "/rules"

func newRuleFixtures(t *testing.T) *testPackages {
	p := newTestPackages(t)
	p.add(ruleFixtures, `package rules
import "github.com/frederik-jatzkowski/go-lean/pkg/lean"
type Node struct{ Name string }
func (Node) UseName() string
type Text string
type FirstIndex struct{}
type SecondIndex struct{}
type FirstToken struct{}
type SecondToken struct{}
type ThirdToken struct{}
func FirstCheck(Node) lean.Result[bool, lean.List[string]]
func SecondCheck(Node) lean.Result[bool, lean.List[string]]
func Initialize(Node) struct{}
func Rename(Node, SecondIndex, FirstIndex) lean.Option[Node]
func Shorten(Node, SecondIndex) lean.Option[Node]
func Compute(Node, SecondIndex, FirstIndex) lean.Result[Text, lean.List[string]]
type Diagnostics = lean.List[string]
`)
	return p
}

func TestFactoriesTakeRulesInArgumentOrder(t *testing.T) {
	p := newRuleFixtures(t)
	node := p.typ(ruleFixtures, "Node")
	tokens := Syntax().TokenFactory(nil)
	first := tokens.Pattern("First", "a")
	second := tokens.Pattern("Second", "b", tokens.String("Value"))
	spec := tokens.Spec(second, first)
	if len(spec.rules) != 2 || spec.rules[0].Name != "Second" || spec.rules[1].Field != "" {
		t.Fatal(spec.rules)
	}

	syntax := Syntax().SyntaxFactory(nil)
	root := syntax.NonTerminal("Root")
	ast := syntax.Spec(root, syntax.Productions(syntax.Production(root, "Empty")))
	definitions := Passes().DefinitionFactory(ast)
	declaration := definitions.Declare(node, p.method(ruleFixtures, "Node", "UseName"), definitions.VisibleAfter(node))
	pass := definitions.Pass(definitions.Namespace("names", definitions.Declarations(declaration), definitions.Scopes(definitions.IndependentScope(node))))
	if len(pass.rules) != 1 || !slices.Equal(pass.scopes[node], []namespaceScope{{"names", true}}) {
		t.Fatal(pass.rules, pass.scopes)
	}
}

func TestPrecedenceGroupsTokens(t *testing.T) {
	p := newRuleFixtures(t)
	names := []string{"FirstToken", "SecondToken", "ThirdToken"}
	p.universe.MethodConstant = func(receiver *Type, _ string) (constant.Value, error) {
		return constant.MakeInt64(int64(slices.Index(names, receiver.Name()) + 1)), nil
	}
	f := Syntax().SyntaxFactory(nil)
	first, second, third := f.Term(p.typ(ruleFixtures, names[0]), nil), f.Term(p.typ(ruleFixtures, names[1]), nil), f.Term(p.typ(ruleFixtures, names[2]), nil)
	expr := f.NonTerminal("Expr")
	spec := f.Spec(expr, f.Productions(
		f.Production(expr, "First", first), f.Production(expr, "Second", second), f.Production(expr, "Third", third),
	), f.Precedence(f.Left(third), f.Right(first, second)))
	grammar, err := spec.compileGrammar()
	if err != nil {
		t.Fatal(err)
	}
	levels := grammar.Precedence
	if len(levels) != 2 || levels[0].Right || !levels[1].Right ||
		!slices.Equal(levels[0].Names, names[2:]) || !slices.Equal(levels[1].Names, names[:2]) {
		t.Fatalf("unexpected precedence levels: %#v", levels)
	}
}

func TestAttributeIndexBelongsToItsRule(t *testing.T) {
	p := newRuleFixtures(t)
	f := Attributes().PassFactory(p.typ(ruleFixtures, "Text"), nil, nil)
	plain := f.For(p.typ(ruleFixtures, "Node")).Use(p.text("plain"))
	indexed := plain.IndexBy(nil, p.method(ruleFixtures, "Node", "UseName"))
	pass := f.Pass(f.Rules(plain, indexed))
	if len(pass.rules) != 2 || pass.rules[0].indexed || !pass.rules[1].indexed {
		t.Fatal(pass.rules)
	}
}

func TestValidationKeepsCheckOrder(t *testing.T) {
	p := newRuleFixtures(t)
	first, second := p.fn(ruleFixtures, "FirstCheck"), p.fn(ruleFixtures, "SecondCheck")
	f := Passes().ValidationFactory(nil)
	pass := f.Pass(f.Check(first), f.Check(second))
	if len(pass.checks) != 2 || pass.checks[0].helper != first || pass.checks[1].helper != second {
		t.Fatal(pass.checks)
	}
}

func TestHelperSignatures(t *testing.T) {
	p := newRuleFixtures(t)
	text := p.typ(ruleFixtures, "Text")
	first := attrIndexFixture{"first", "FirstIndex", text}
	second := attrIndexFixture{"second", "SecondIndex", text}
	ctx := stageContext{
		StageLocation: stageLocation{ImportPath: ruleFixtures},
		Dependencies:  map[string]stageLocation{"first": {ImportPath: ruleFixtures}, "second": {ImportPath: ruleFixtures}},
	}
	ctx.Compiler.Diagnostics = p.typ(ruleFixtures, "Diagnostics")
	validation, transform := Passes().ValidationFactory(nil), Passes().TransformFactory(nil)
	for _, test := range []struct {
		render func(stageContext) ([]SourceFile, error)
		want   string
	}{
		{validation.Pass(validation.Check(p.fn(ruleFixtures, "Rename"))).render, "validation helper " + ruleFixtures + ".Rename must take a node and return a lean.Result"},
		{validation.Pass(validation.Check(p.fn(ruleFixtures, "Initialize"))).render, "Initialize must take a node and return a lean.Result"},
		{transform.Pass(transform.Driver(transform.TopDown()), transform.Rules(transform.Rewrite(p.fn(ruleFixtures, "FirstCheck")))).render, "FirstCheck must take a node and return a lean.Option of the same type"},
		{transform.Pass(transform.Driver(transform.TopDown()), transform.Rules(transform.Rewrite(nil))).render, "expected a named helper function"},
	} {
		if _, err := test.render(ctx); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("got %v, want %s", err, test.want)
		}
	}
	renderer := &attrRender{ctx: ctx, imports: map[string]string{}, inputs: map[string]string{}}
	for _, test := range []struct {
		helper  string
		indexes []indexProducer
		want    string
	}{
		{"Rename", nil, "must take a node and 0 indexes"},
		{"Rename", []indexProducer{second}, "must take a node and 1 indexes"},
		{"Rename", []indexProducer{first, second}, "index argument 1 must be " + ruleFixtures + ".FirstIndex"},
		{"Rename", []indexProducer{second, attrIndexFixture{stage: "first", name: "FirstIndex"}}, "first does not publish an index"},
		{"Rename", []indexProducer{second, nil}, "missing index producer"},
	} {
		if _, err := new(indexArguments).call(renderer, p.fn(ruleFixtures, test.helper), test.indexes); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("got %v, want %s", err, test.want)
		}
	}
	// Both helpers read the second index, which the pass takes only once.
	arguments := indexArguments{}
	for _, test := range []struct {
		helper  string
		indexes []indexProducer
		want    string
	}{
		{"Shorten", []indexProducer{second}, "Shorten(node, index0)"},
		{"Rename", []indexProducer{second, first}, "Rename(node, index0, index1)"},
	} {
		call, err := arguments.call(renderer, p.fn(ruleFixtures, test.helper), test.indexes)
		if err != nil || !strings.HasSuffix(call.render("node"), test.want) {
			t.Errorf("got %s, %v, want %s", call.render("node"), err, test.want)
		}
	}
	if !slices.Equal(arguments.stages, []string{"second", "first"}) {
		t.Errorf("got %v", arguments.stages)
	}
}

func TestLowerSequenceExplicitItem(t *testing.T) {
	p := newRuleFixtures(t)
	text := p.typ(ruleFixtures, "Text")
	f := IR().LoweringFactory(nil, nil, nil)
	pass := f.Pass(nil, p.fn(ruleFixtures, "Initialize"), f.For(p.typ(ruleFixtures, "Node")).Sequence(text))
	if len(pass.rules) != 1 || len(pass.rules[0].expr.args) != 0 || pass.rules[0].expr.item != text {
		t.Fatal(pass.rules)
	}
}

func TestPipelineRejectsDifferentAnalysisDiagnostics(t *testing.T) {
	p := newRuleFixtures(t)
	settings := p.typ(testSettings, "Settings")
	outer := CompilerTypes{Compiler{Settings: settings, Diagnostic: p.typ(testSettings, "Diagnostic")}}
	inner := CompilerTypes{Compiler{Settings: settings, Diagnostic: p.typ(ruleFixtures, "Node")}}
	pipeline := Pipelines().PipelineFactory(nil, nil, nil, outer).Pipeline(Pipelines().AnalysisFactory(nil, nil, nil, inner).Analysis())
	if _, err := pipelineOwners(pipeline.steps, settings, outer.config.Diagnostic); err == nil || !strings.Contains(err.Error(), "incompatible compiler diagnostics") {
		t.Fatalf("got %v, want incompatible compiler diagnostics", err)
	}
}

type attrIndexFixture struct {
	stage string
	name  string
	key   *Type
}

func (index attrIndexFixture) producerKey() string { return index.stage }
func (index attrIndexFixture) indexInfo() (attrIndex, *Type, string, error) {
	return attrIndex{key: index.key}, index.key, index.name, nil
}

func TestAttributeComputeIndexArguments(t *testing.T) {
	p := newRuleFixtures(t)
	text, node, compute := p.typ(ruleFixtures, "Text"), p.typ(ruleFixtures, "Node"), p.fn(ruleFixtures, "Compute")
	f := Attributes().PassFactory(text, nil, nil)
	first := attrIndexFixture{"first", "FirstIndex", text}
	second := attrIndexFixture{"second", "SecondIndex", text}
	variant := f.For(node)
	pass := f.Pass(f.Rules(variant.Compute(compute, second, first)))
	ctx := stageContext{
		StageLocation: stageLocation{ImportPath: ruleFixtures},
		Dependencies: map[string]stageLocation{
			"first":  {ImportPath: ruleFixtures},
			"second": {ImportPath: ruleFixtures},
		},
	}
	ctx.Compiler.Diagnostics = p.typ(ruleFixtures, "Diagnostics")
	renderer := &attrRender{ctx: ctx, imports: map[string]string{}, inputs: map[string]string{}}
	target := attrVariant{name: "Node"}
	expr, _, _, err := renderer.ruleExpression(pass, target, pass.rules[0], nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(expr, ",entered.Input0,entered.Input1)") {
		t.Fatalf("unexpected index argument order in %s", expr)
	}
	reversed := variant.Compute(compute, first, second).attribute()
	if _, _, _, err := renderer.ruleExpression(pass, target, &reversed, nil); err == nil || !strings.Contains(err.Error(), "index argument 1") {
		t.Fatalf("expected incompatible index argument, got %v", err)
	}
	unindexed := variant.Compute(compute, attrIndexFixture{stage: "first", name: "FirstIndex"}, first).attribute()
	if _, _, _, err := renderer.ruleExpression(pass, target, &unindexed, nil); err == nil || !strings.Contains(err.Error(), "does not publish an index") {
		t.Fatalf("expected a missing index, got %v", err)
	}
}
