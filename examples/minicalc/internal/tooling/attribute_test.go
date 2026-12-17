//go:build gosetta

package tooling

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/secondary"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func attrContext() gosetta.StageContext {
	return gosetta.StageContext{
		StageLocation: gosetta.StageLocation{Package: "tooling", ImportPath: reflect.TypeFor[attributeFixture]().PkgPath()},
		Dependencies: map[string]gosetta.StageLocation{
			"syntax": {ImportPath: reflect.TypeFor[syntax.Program]().PkgPath()},
			"first":  {ImportPath: reflect.TypeFor[symbolsmodel.Key]().PkgPath()},
			"second": {ImportPath: reflect.TypeFor[secondary.Key]().PkgPath()},
		},
	}
}

type attributeFixture struct{}

func TestAttributeReferenceUsesSelectedTable(t *testing.T) {
	table := gosetta.NewDefPassFactory(syntax.Spec()).Table(symbols.Spec(), "first")
	f := gosetta.NewAttrPassFactory[symbolsmodel.Key](syntax.Spec(), "DefKey")
	spec := f.Pass(f.For[syntax.VarExpr]().FromReference(table, syntax.VarExpr.UseName))
	files, err := spec.Generate(attrContext())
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
		{"unknown variant", "not an upstream AST variant", extra.Pass(extra.For[syntax.CompileError]().Use(1))},
		{"invalid attribute type", "unsupported attribute type", unsupported.Pass(unsupported.For[syntax.VarExpr]().Use([]string{"value"}))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.pass.Generate(attrContext()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}
