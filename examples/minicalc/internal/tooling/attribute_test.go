//go:build gosetta

package tooling

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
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
