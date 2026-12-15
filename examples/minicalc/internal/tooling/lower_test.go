//go:build gosetta

package tooling

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func desugarGrammar() *gosetta.SyntaxSpec {
	expr := gosetta.NonTerminal("Expr")
	return gosetta.NewSyntaxSpec().Start(expr).Grammar(
		gosetta.From(expr).Produce().Payload[tokens.IntToken]("Value").As("Literal"),
		gosetta.From(expr).Produce().Term[tokens.LParenToken]().Child(expr, "Inner").Term[tokens.RParenToken]().As("Group"),
		gosetta.From(expr).Produce().Term[tokens.LetToken]().Child(expr, "Condition").Term[tokens.AssignToken]().Child(expr, "Body").Term[tokens.SemicolonToken]().As("Unless"),
	)
}
func desugarIR() *gosetta.IRSpec {
	sort := gosetta.IRSort("Expr")
	return gosetta.NewIRSpec().Root(sort).Enum(sort).
		Variant("Empty").EndVariant().
		Variant("Value").Field[int64]("Value").EndVariant().
		Variant("Not").SortField("Value", sort).EndVariant().
		Variant("If").SortField("Condition", sort).SortField("Body", sort).SortField("Otherwise", sort).EndVariant().
		EndEnum()
}
func desugarContext() gosetta.StageContext {
	ctx := attrContext()
	ctx.Dependencies["surface"] = gosetta.StageLocation{ImportPath: reflect.TypeFor[surface.Expr]().PkgPath()}
	ctx.Dependencies["core"] = gosetta.StageLocation{ImportPath: reflect.TypeFor[core.Expr]().PkgPath()}
	return ctx
}
func TestLowerDesugaring(t *testing.T) {
	spec := gosetta.NewLowerPass(desugarGrammar(), desugarIR()).
		On[surface.Group]().Return(gosetta.LoweredChild(surface.Group.UseInner)).EndRule().
		On[surface.Unless]().Build(core.MakeIf,
		gosetta.Construct(core.MakeNot, gosetta.LoweredChild(surface.Unless.UseCondition)),
		gosetta.LoweredChild(surface.Unless.UseBody), gosetta.Construct(core.MakeEmpty)).EndRule().
		On[surface.Literal]().Compute(core.LowerValue, gosetta.Field(surface.Literal.UseValue)).EndRule()
	ctx := desugarContext()
	ctx.Package = "mapping"
	files, err := spec.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	source := files[0].Source
	if _, err := parser.ParseFile(token.NewFileSet(), files[0].Filename, source, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	first := strings.Index(source, "lowerExpr(node.Condition)")
	second := strings.Index(source, "lowerExpr(node.Body)")
	if first < 0 || second <= first || !strings.Contains(source, "MakeIf(") || !strings.Contains(source, "MakeNot(") || !strings.Contains(source, "MakeEmpty()") || !strings.Contains(source, "lowerExpr(node.Inner)") {
		t.Fatal(source)
	}
	dir := t.TempDir()
	emitted := filepath.Join(dir, files[0].Filename)
	if err := os.WriteFile(emitted, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	overlayTarget, err := filepath.Abs(filepath.Join("testdata", "desugar", "mapping", files[0].Filename))
	if err != nil {
		t.Fatal(err)
	}
	overlay, err := json.Marshal(struct{ Replace map[string]string }{map[string]string{overlayTarget: emitted}})
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(config, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-overlay", config, "./testdata/desugar/mapping")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated mapping failed: %v\n%s", err, output)
	}
}
func returningScalar() int64 { return 1 }
func TestLowerRejectsConflictingResult(t *testing.T) {
	spec := gosetta.NewLowerPass(desugarGrammar(), desugarIR()).
		On[surface.Literal]().Build(core.MakeValue, gosetta.Field(surface.Literal.UseValue)).EndRule().
		On[surface.Group]().Compute(returningScalar).EndRule().
		On[surface.Unless]().Return(gosetta.LoweredChild(surface.Unless.UseBody)).EndRule()
	if _, err := spec.Generate(desugarContext()); err == nil || !strings.Contains(err.Error(), "expected") || !strings.Contains(err.Error(), "Group") {
		t.Fatalf("expected conflicting result, got %v", err)
	}
}

func TestLowerRejectsInvalidRules(t *testing.T) {
	for _, tt := range []struct {
		name string
		want string
		add  func(*gosetta.LowerSpec)
	}{
		{"missing", "missing lowering rule", func(*gosetta.LowerSpec) {}},
		{"duplicate", "duplicate lowering rule", func(p *gosetta.LowerSpec) {
			p.On[surface.Literal]().Build(core.MakeValue, gosetta.Field(surface.Literal.UseValue)).EndRule()
		}},
		{"selector", "requires a generated field accessor", func(p *gosetta.LowerSpec) {
			p.On[surface.Unless]().Return(gosetta.LoweredChild(surface.Group.UseInner)).EndRule()
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := gosetta.NewLowerPass(desugarGrammar(), desugarIR()).
				On[surface.Literal]().Build(core.MakeValue, gosetta.Field(surface.Literal.UseValue)).EndRule().
				On[surface.Group]().Return(gosetta.LoweredChild(surface.Group.UseInner)).EndRule()
			tt.add(p)
			if _, err := p.Generate(desugarContext()); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want %q, got %v", tt.want, err)
			}
		})
	}
}

func TestLowerSequenceAnnotationAndRuleOrder(t *testing.T) {
	unused := gosetta.NonTerminal("Unused")
	newSpec := func() *gosetta.LowerSpec {
		return gosetta.NewLowerPass(desugarGrammar().Grammar(gosetta.From(unused).Produce().As("UnusedNode")), desugarIR())
	}
	addLiteral := func(p *gosetta.LowerSpec) {
		p.On[surface.Literal]().Build(core.MakeValue, gosetta.Field(surface.Literal.UseValue)).EndRule()
	}
	addGroup := func(p *gosetta.LowerSpec) {
		p.On[surface.Group]().Return(gosetta.LoweredChild(surface.Group.UseInner)).EndRule()
	}
	addUnless := func(p *gosetta.LowerSpec) {
		p.On[surface.Unless]().Return(gosetta.LoweredChild(surface.Unless.UseBody)).EndRule()
	}
	p := newSpec()
	addLiteral(p)
	addGroup(p)
	addUnless(p)
	p.On[surface.UnusedNode]().Sequence().EndSequence().EndRule()
	if _, err := p.Generate(desugarContext()); err == nil || !strings.Contains(err.Error(), "SequenceOf") {
		t.Fatalf("expected ambiguous empty sequence, got %v", err)
	}

	var first string
	for i, register := range [][]func(*gosetta.LowerSpec){{addLiteral, addGroup, addUnless}, {addUnless, addGroup, addLiteral}} {
		p := newSpec()
		p.On[surface.UnusedNode]().SequenceOf[core.Expr]().EndSequence().EndRule()
		for _, add := range register {
			add(p)
		}
		files, err := p.Generate(desugarContext())
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = files[0].Source
		} else if first != files[0].Source {
			t.Fatal("rule registration order changed generated code")
		}
	}
}
