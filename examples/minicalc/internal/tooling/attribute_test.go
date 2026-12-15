//go:build gosetta

package tooling

import (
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

func combineKeys(primary symbols.Key, secondary secondary.Key) uint32 {
	return primary.ID + secondary.ID
}

func attrContext() gosetta.StageContext {
	return gosetta.StageContext{
		StageLocation: gosetta.StageLocation{Package: "tooling", ImportPath: reflect.TypeFor[attributeFixture]().PkgPath()},
		Dependencies: map[string]gosetta.StageLocation{
			"syntax": {ImportPath: reflect.TypeFor[syntax.Program]().PkgPath()},
			"first":  {ImportPath: reflect.TypeFor[symbols.Key]().PkgPath()},
			"second": {ImportPath: reflect.TypeFor[secondary.Key]().PkgPath()},
		},
	}
}

type attributeFixture struct{}

func TestAttributeTwoTableInputs(t *testing.T) {
	first := symbols.Spec().Table("first")
	second := symbols.Spec().Table("second")
	build := func(a, b gosetta.TableInput) *gosetta.AttrSpec {
		return gosetta.NewAttrPass(syntax.Spec()).
			Attribute[uint32]("Combined").
			Rule[syntax.VarExpr]().Compute(combineKeys,
			gosetta.ReferenceKey(a, syntax.VarExpr.UseName),
			gosetta.ReferenceKey(b, syntax.VarExpr.UseName)).EndRule()
	}
	files, err := build(first, second).Generate(attrContext())
	if err != nil {
		t.Fatal(err)
	}
	source := files[0].Source
	if _, err := parser.ParseFile(token.NewFileSet(), files[0].Filename, source, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"entered.Input0.ResolveAt(node.Name,entered.Clock)", "entered.Input1.ResolveAt(node.Name,entered.Clock)", "combineKeys(reference0.UnwrapOr(", "reference1.UnwrapOr("} {
		if !strings.Contains(source, expected) {
			t.Errorf("generated rule lacks %q", expected)
		}
	}
	if _, err := build(second, first).Generate(attrContext()); err == nil || !strings.Contains(err.Error(), "selected table key") {
		t.Fatalf("swapped key types: %v", err)
	}
}

func TestAttributeInvalidRules(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		pass       *gosetta.AttrSpec
	}{
		{"collision", "field collision", gosetta.NewAttrPass(syntax.Spec()).Attribute[string]("Name").Rule[syntax.VarExpr]().Use("test").EndRule()},
		{"duplicate", "duplicate", gosetta.NewAttrPass(syntax.Spec()).Attribute[uint32]("Extra").Rule[syntax.VarExpr]().Use(uint32(1)).EndRule().Rule[syntax.VarExpr]().Use(uint32(2)).EndRule()},
		{"uncovered child", "missing attribute", gosetta.NewAttrPass(syntax.Spec()).Attribute[uint32]("Extra").Rule[syntax.GroupExpr]().FromChild(syntax.GroupExpr.UseInner).EndRule()},
		{"unknown variant", "not an upstream AST variant", gosetta.NewAttrPass(syntax.Spec()).Attribute[uint32]("Extra").Rule[syntax.CompileError]().Use(uint32(1)).EndRule()},
		{"invalid attribute type", "unsupported attribute type", gosetta.NewAttrPass(syntax.Spec()).Attribute[[]string]("Extra").Rule[syntax.VarExpr]().Use([]string{"value"}).EndRule()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.pass.Generate(attrContext()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}
