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
	f := gosetta.NewAttrPassFactory[symbolsmodel.Key](syntax.Spec(), "DefKey")
	spec := f.Pass(f.For[syntax.VarExpr]().FromReference(table, syntax.VarExpr.UseName))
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
	name := gosetta.NewAttrPassFactory[string](syntax.Spec(), "Name")
	extra := gosetta.NewAttrPassFactory[uint32](syntax.Spec(), "Extra")
	unsupported := gosetta.NewAttrPassFactory[[]string](syntax.Spec(), "Extra")
	variable := extra.For[syntax.VarExpr]()
	for _, tc := range []struct {
		name, want string
		pass       *gosetta.AttrSpec
	}{
		{"collision", "field collision", name.Pass(name.For[syntax.VarExpr]().Use("test"))},
		{"duplicate", "duplicate", extra.Pass(variable.Use(1), variable.Use(2))},
		{"uncovered child", "missing attribute", extra.Pass(extra.For[syntax.GroupExpr]().FromChild(syntax.GroupExpr.UseInner))},
		{"unknown variant", "missing direct dependency for AST", extra.Pass(extra.For[build.Diagnostic]().Use(1))},
		{"invalid attribute type", "unsupported attribute type", unsupported.Pass(unsupported.For[syntax.VarExpr]().Use([]string{"value"}))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := specgen.Render(tc.pass, attrContext()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}
