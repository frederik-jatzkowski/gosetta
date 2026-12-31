//go:build gosetta

package tooling

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/secondary"
)

func attrContext() specgen.Context {
	return specgen.Context{
		StageLocation: specgen.StageLocation{Package: "tooling", ImportPath: reflect.TypeFor[attributeFixture]().PkgPath()},
		Dependencies: map[string]specgen.StageLocation{
			"syntax": {ImportPath: reflect.TypeFor[syntax.Program]().PkgPath()},
			"first":  {ImportPath: reflect.TypeFor[symbolsmodel.Key]().PkgPath()},
			"second": {ImportPath: reflect.TypeFor[secondary.Key]().PkgPath()},
		},
	}
}

type attributeFixture struct{}

func TestAttributeReferenceUsesSelectedTable(t *testing.T) {
	table := symbols.Spec()
	upstream := syntax.Spec()
	tree := gosetta.Attributes().TreeFactory[symbolsmodel.Key]()
	f := gosetta.Attributes().PassFactory(tree.From(upstream, "DefKey", tree.On[syntax.VarExpr]()), upstream)
	spec := f.Pass(f.Indices(), f.Rules(f.For[syntax.VarExpr]().FromReference(table, syntax.VarExpr.UseName)))
	files, err := specgen.Render(spec, attrContext())
	if err != nil {
		t.Fatal(err)
	}
	source := files[0].Source
	if _, err := parser.ParseFile(token.NewFileSet(), files[0].Filename, source, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(source, "entered.Input0.ResolveAt(node.Name,entered.Clock)") {
		t.Fatal(source)
	}
}

func TestAttributeInvalidRules(t *testing.T) {
	upstream := syntax.Spec()
	nameTree := gosetta.Attributes().TreeFactory[string]()
	name := gosetta.Attributes().PassFactory(nameTree.From(upstream, "Name", nameTree.On[syntax.VarExpr]()), upstream)
	extraTree := gosetta.Attributes().TreeFactory[uint32]()
	extra := gosetta.Attributes().PassFactory(extraTree.From(upstream, "Extra", extraTree.On[syntax.VarExpr]()), upstream)
	unsupportedTree := gosetta.Attributes().TreeFactory[[]string]()
	unsupported := gosetta.Attributes().PassFactory(unsupportedTree.From(upstream, "Extra", unsupportedTree.On[syntax.VarExpr]()), upstream)
	spanTree := gosetta.Attributes().TreeFactory[uint32]()
	span := gosetta.Attributes().PassFactory(spanTree.From(upstream, "Span", spanTree.On[syntax.VarExpr]()), upstream)
	mismatch := gosetta.Attributes().PassFactory(extraTree.From(upstream, "Extra", extraTree.On[syntax.VarExpr]()), desugarIR())
	variable := extra.For[syntax.VarExpr]()

	for _, tc := range []struct {
		name, want string
		pass       *gosetta.AttrSpec
	}{
		{"collision", "field collision", name.Pass(name.Indices(), name.Rules(name.For[syntax.VarExpr]().Use("test")))},
		{"reserved span", "field collision Span", span.Pass(span.Indices(), span.Rules(span.For[syntax.VarExpr]().Use(1)))},
		{"duplicate", "duplicate", extra.Pass(extra.Indices(), extra.Rules(variable.Use(1), variable.Use(2)))},
		{"missing rule", "exactly one rule", extra.Pass(extra.Indices(), extra.Rules())},
		{"upstream mismatch", "does not match executable upstream", mismatch.Pass(mismatch.Indices(), mismatch.Rules(mismatch.For[syntax.VarExpr]().Use(1)))},
		{"unknown variant", "no matching target", extra.Pass(extra.Indices(), extra.Rules(extra.For[build.Diagnostic]().Use(1)))},
		{"invalid attribute type", "unsupported attribute type", unsupported.Pass(unsupported.Indices(), unsupported.Rules(unsupported.For[syntax.VarExpr]().Use([]string{"value"})))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := specgen.Render(tc.pass, attrContext()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

type swappedStep struct{ State, Value uint64 }

func SwappedState(uint64) lean.Result[swappedStep, build.Diagnostics] {
	return lean.Ok[swappedStep, build.Diagnostics](swappedStep{})
}

type plainStep struct{ Attribute, State uint64 }

func NextState(state uint64) lean.Result[plainStep, build.Diagnostics] {
	return lean.Ok[plainStep, build.Diagnostics](plainStep{state, state + 1})
}
func BareState(state uint64) plainStep { return plainStep{state, state + 1} }
func StateWithNode(state uint64, _ slotsmodel.Number) lean.Result[plainStep, build.Diagnostics] {
	return NextState(state)
}
func FirstState(numberedmodel.Program) uint64        { return 1 }
func FirstOfNode(numberedmodel.ProgramNode) uint64   { return 1 }
func FirstList(numberedmodel.Program) lean.List[int] { return lean.List[int]{} }

// slotsContext places a pass in the package of the slot fixture's output tree.
func slotsContext() specgen.Context {
	input, output := reflect.TypeFor[numberedmodel.Program]().PkgPath(), reflect.TypeFor[slotsmodel.Program]().PkgPath()
	return specgen.Context{
		StageLocation: specgen.StageLocation{Package: "slotsmodel", ImportPath: output},
		Dependencies:  map[string]specgen.StageLocation{input: {Package: "numberedmodel", ImportPath: input}},
	}
}

func TestStatefulAttributeRules(t *testing.T) {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	one := tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]())
	all := tree.From(numberedtree.Spec(), "Slot", tree.OnAll())
	mixed := tree.From(numberedtree.Spec(), "Slot", tree.OnAll(), tree.On[numberedmodel.Number]())
	f := gosetta.Attributes().StatefulPassFactory[uint64](one, numbered.Spec())
	onAll := gosetta.Attributes().StatefulPassFactory[uint64](all, numbered.Spec())
	onMixed := gosetta.Attributes().StatefulPassFactory[uint64](mixed, numbered.Spec())
	list := gosetta.Attributes().StatefulPassFactory[lean.List[int]](one, numbered.Spec())
	ordinary := gosetta.Attributes().PassFactory(all, numbered.Spec())
	number := f.For[numberedmodel.Number]()

	for _, tc := range []struct {
		name, want string
		pass       any
	}{
		{"shared rule on one variant", "", f.Pass(FirstState, f.Rule(NextState))},
		{"shared rule on all variants", "", onAll.Pass(FirstState, onAll.Rule(NextState))},
		{"variant rule", "", f.Pass(FirstState, f.Rules(number.Compute(StateWithNode)))},
		{"step fields", "must return a named struct with the fields Attribute (uint64) and State (uint64)", f.Pass(FirstState, f.Rule(SwappedState))},
		{"infallible step", "in a compiler result", f.Pass(FirstState, f.Rule(BareState))},
		{"shared rule with node", "must take only the state", f.Pass(FirstState, f.Rule(StateWithNode))},
		{"variant rule without node", "must take the state and output variant Number", f.Pass(FirstState, f.Rules(number.Compute(NextState)))},
		{"missing rule", "exactly one rule", f.Pass(FirstState, f.Rules())},
		{"duplicate rule", "duplicate", f.Pass(FirstState, f.Rules(number.Compute(StateWithNode), number.Compute(StateWithNode)))},
		{"first state", "must take", f.Pass(FirstOfNode, f.Rule(NextState))},
		{"state type", "unsupported state type", list.Pass(FirstList, list.Rule(NextState))},
		{"mixed targets", "OnAll cannot be combined with other attribute targets", onMixed.Pass(FirstState, onMixed.Rule(NextState))},
		{"ordinary pass on all variants", "exactly one rule", ordinary.Pass(ordinary.Indices(), ordinary.Rules(ordinary.For[numberedmodel.Number]().Use(1)))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files, err := specgen.Render(tc.pass, slotsContext())
			switch {
			case tc.want == "" && err != nil:
				t.Fatal(err)
			case tc.want == "":
				if _, err := parser.ParseFile(token.NewFileSet(), files[0].Filename, files[0].Source, parser.AllErrors); err != nil {
					t.Fatal(err)
				}
			case err == nil || !strings.Contains(err.Error(), tc.want):
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestOnAllInOrdinaryPass(t *testing.T) {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().PassFactory(tree.From(desugarGrammar(), "Weight", tree.OnAll()), desugarGrammar())
	files, err := specgen.Render(f.Pass(f.Indices(), f.Rules(
		f.For[surface.Literal]().Use(1), f.For[surface.Group]().Use(2), f.For[surface.Unless]().Use(3),
	)), desugarContext())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(files[0].Source, "Weight uint64"); got != 3 {
		t.Fatalf("got %d attributed variants", got)
	}
}
