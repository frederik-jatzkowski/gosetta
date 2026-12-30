//go:build gosetta

package tooling

import (
	"encoding/json"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/mapping"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func desugarGrammar() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	expr := f.NonTerminal("Expr")
	return f.Spec(expr, f.Productions(
		f.Production(expr, "Literal", f.Payload[tokens.IntToken]("Text")),
		f.Production(expr, "Group", f.Term[tokens.LParenToken](), f.Child(expr, "Inner"), f.Term[tokens.RParenToken]()),
		f.Production(expr, "Unless", f.Term[tokens.LetToken](), f.Child(expr, "Condition"), f.Term[tokens.AssignToken](), f.Child(expr, "Body"), f.Term[tokens.SemicolonToken]()),
	))
}

func desugarIR() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	sort := f.Sort("Expr")
	return f.Spec(sort, f.Enum(sort,
		f.Variant("Empty"),
		f.Variant("Value", f.Field[int64]("Value")),
		f.Variant("Not", f.SortField("Value", sort)),
		f.Variant("If", f.SortField("Condition", sort), f.SortField("Body", sort), f.SortField("Otherwise", sort)),
		f.Variant("Block", f.ListField("Items", sort)),
	))
}
func desugarContext() specgen.Context {
	ctx := attrContext()
	ctx.ImportPath = reflect.TypeFor[attributeFixture]().PkgPath() + "/testdata/desugar/mapping"
	ctx.Package = "mapping"
	ctx.Dependencies["surface"] = specgen.StageLocation{ImportPath: reflect.TypeFor[surface.Expr]().PkgPath()}
	ctx.Dependencies["core"] = specgen.StageLocation{ImportPath: reflect.TypeFor[core.Expr]().PkgPath()}
	return ctx
}
func TestLowerDesugaring(t *testing.T) {
	syn := gosetta.Syntax().SyntaxFactory(build.Types())
	expr, items := syn.NonTerminal("Expr"), syn.NonTerminal("Items")
	grammar := syn.Spec(expr, syn.Productions(
		syn.Production(expr, "Literal", syn.Payload[tokens.IntToken]("Text")),
		syn.Production(expr, "Group", syn.Term[tokens.LParenToken](), syn.Child(expr, "Inner"), syn.Term[tokens.RParenToken]()),
		syn.Production(expr, "Unless", syn.Term[tokens.LetToken](), syn.Child(expr, "Condition"), syn.Term[tokens.AssignToken](), syn.Child(expr, "Body"), syn.Term[tokens.SemicolonToken]()),
		syn.Production(expr, "Block", syn.Term[tokens.SemicolonToken](), syn.Child(items, "Items"), syn.Term[tokens.RParenToken]()),
		syn.Production(items, "Item", syn.Payload[tokens.IntToken]("Text")),
		syn.Production(items, "Pair", syn.Child(items, "Left"), syn.Term[tokens.AssignToken](), syn.Child(items, "Right")),
	), syn.Precedence(syn.Right(syn.Term[tokens.AssignToken]())))
	f := gosetta.IR().LoweringFactory[int64](grammar, desugarIR())
	group, unless := f.For[surface.Group](), f.For[surface.Unless]()
	block, pair := f.For[surface.Block](), f.For[surface.Pair]()
	item := f.For[surface.Item]()
	spec := f.Pass(mapping.InitialContext,
		group.WithContext(group.Child[core.Expr](surface.Group.UseInner), mapping.EnterGroup),
		unless.Build(mapping.MakeUnless,
			unless.Child[core.Expr](surface.Unless.UseCondition),
			unless.WithContext(unless.Child[core.Expr](surface.Unless.UseBody), mapping.EnterUnless),
		),
		f.For[surface.Literal]().Compute(mapping.LowerValue),
		block.Build(core.MakeBlock, block.Sequence(block.WithContext(block.Child[lean.List[core.Expr]](surface.Block.UseItems), mapping.EnterBlock))),
		item.Sequence(item.Emit(mapping.EmitItem)),
		pair.Sequence(
			pair.WithContext(pair.Child[lean.List[core.Expr]](surface.Pair.UseLeft), mapping.EnterPair),
			pair.Child[lean.List[core.Expr]](surface.Pair.UseRight),
		),
	)
	ctx := desugarContext()
	ctx.Package = "mapping"
	files, err := specgen.Render(spec, ctx)
	if err != nil {
		t.Fatal(err)
	}
	source := files[0].Source
	if _, err := parser.ParseFile(token.NewFileSet(), files[0].Filename, source, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	first := strings.Index(source, "lowerExpr(node.Condition,context)")
	second := strings.Index(source, "lowerExpr(node.Body,step")
	if first < 0 || second <= first || !strings.Contains(source, "MakeUnless(") || !strings.Contains(source, "lowerExpr(node.Inner,step") {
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
func TestLowerRejectsConflictingResult(t *testing.T) {
	f := gosetta.IR().LoweringFactory[int64](desugarGrammar(), desugarIR())
	literal := f.For[surface.Literal]()
	spec := f.Pass(mapping.InitialContext,
		literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText)),
		f.For[surface.Group]().Compute(mapping.ReturningScalar),
		f.For[surface.Unless]().Child[core.Expr](surface.Unless.UseBody),
	)
	if _, err := specgen.Render(spec, desugarContext()); err == nil || !strings.Contains(err.Error(), "expected") || !strings.Contains(err.Error(), "Group") {
		t.Fatalf("expected conflicting result, got %v", err)
	}
}

func TestLowerRejectsInvalidRules(t *testing.T) {
	f := gosetta.IR().LoweringFactory[int64](desugarGrammar(), desugarIR())
	literal, group, unless := f.For[surface.Literal](), f.For[surface.Group](), f.For[surface.Unless]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	forward := group.Child[core.Expr](surface.Group.UseInner)
	child := unless.Child[core.Expr](surface.Unless.UseBody)
	for _, tt := range []struct {
		name, want string
		spec       *gosetta.LowerSpec
	}{
		{"missing", "missing lowering rule", f.Pass(mapping.InitialContext, value, forward)},
		{"duplicate", "duplicate lowering rule", f.Pass(mapping.InitialContext, value, forward, value)},
		{"duplicate context", "already has a context override", f.Pass(mapping.InitialContext, value, forward,
			unless.WithContext(unless.WithContext(child, mapping.EnterUnless), mapping.EnterUnless))},
		{"build signature", "string", f.Pass(mapping.InitialContext, value, forward, unless.Build(mapping.WrongBuildSignature,
			unless.Child[core.Expr](surface.Unless.UseCondition), child))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := specgen.Render(tt.spec, desugarContext()); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want %q, got %v", tt.want, err)
			}
		})
	}
}

func TestLowerRequiresReachedRules(t *testing.T) {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ir.Spec())
	program, alias, fn := f.For[numberedmodel.ProgramNode](), f.For[numberedmodel.TypeDecl](), f.For[numberedmodel.FnDecl]()
	module := program.Build(ir.MakeModule, program.Child[lean.List[ir.Decl]](numberedmodel.ProgramNode.UseDecls))
	name := alias.Build(ir.MakeAlias, alias.Field(numberedmodel.TypeDecl.UseName), alias.Call(loweredmodel.LowerScalar))
	result := fn.Child[lean.Option[ir.Type]](numberedmodel.FnDecl.UseResult)
	scalar := f.For[numberedmodel.ScalarType]().Compute(loweredmodel.LowerScalar)
	for _, tt := range []struct {
		name, want string
		spec       *gosetta.LowerSpec
	}{
		{"root", "missing lowering rule for ProgramNode", f.Pass(loweredmodel.InitialContext, scalar)},
		{"list", "missing lowering rule for TypeDecl, reached through ProgramNode.Decls", f.Pass(loweredmodel.InitialContext, module)},
		{"optional", "missing lowering rule for ResultNode, reached through FnDecl.Result", f.Pass(loweredmodel.InitialContext, module, name, result)},
		{"unused", "unused lowering rule for ScalarType: no Child or Splice reaches it", f.Pass(loweredmodel.InitialContext, program.Compute(EmptyModule), scalar)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := specgen.Context{
				StageLocation: specgen.StageLocation{Package: "lowered", ImportPath: strings.TrimSuffix(reflect.TypeFor[loweredmodel.Context]().PkgPath(), "/model")},
				Dependencies: map[string]specgen.StageLocation{
					"numbered": {ImportPath: strings.TrimSuffix(reflect.TypeFor[numberedmodel.Program]().PkgPath(), "/model")},
					"ir":       {ImportPath: reflect.TypeFor[ir.Module]().PkgPath()},
				},
			}
			if _, err := specgen.Render(tt.spec, ctx); err == nil || err.Error() != tt.want {
				t.Fatalf("want %q, got %v", tt.want, err)
			}
		})
	}
}

func EmptyModule(loweredmodel.Context, numberedmodel.ProgramNode) lean.Result[ir.Module, build.Diagnostics] {
	return lean.Ok[ir.Module, build.Diagnostics](ir.MakeModule(lean.List[ir.Decl]{}))
}

// The rule order has no effect, and a sort that is never lowered needs no rule.
func TestLowerRuleOrder(t *testing.T) {
	syn := gosetta.Syntax().SyntaxFactory(build.Types())
	expr, unused := syn.NonTerminal("Expr"), syn.NonTerminal("Unused")
	grammar := syn.Spec(expr, syn.Productions(
		syn.Production(expr, "Literal", syn.Payload[tokens.IntToken]("Text")),
		syn.Production(expr, "Group", syn.Child(expr, "Inner")),
		syn.Production(expr, "Unless", syn.Child(expr, "Condition"), syn.Child(expr, "Body")),
		syn.Production(unused, "UnusedNode"),
	))
	f := gosetta.IR().LoweringFactory[int64](grammar, desugarIR())
	literal := f.For[surface.Literal]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	group := f.For[surface.Group]().Child[core.Expr](surface.Group.UseInner)
	unless := f.For[surface.Unless]().Child[core.Expr](surface.Unless.UseBody)
	first, err := specgen.Render(f.Pass(mapping.InitialContext, value, group, unless), desugarContext())
	if err != nil {
		t.Fatal(err)
	}
	second, err := specgen.Render(f.Pass(mapping.InitialContext, unless, group, value), desugarContext())
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Source != second[0].Source {
		t.Fatal("rule registration order changed generated code")
	}
}

func TestGeneratedLists(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "test", "./testdata/lists/...")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated list fixture failed: %v\n%s", err, output)
	}
}

func TestGeneratedIRChain(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "test", "./testdata/irchain")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated IR chain failed: %v\n%s", err, output)
	}
}

func TestLowerRejectsIncompatibleListResult(t *testing.T) {
	f := gosetta.IR().LoweringFactory[struct{}](annotated.Spec(), second.Spec())
	program, declaration, reference := f.For[annotatedmodel.Program](), f.For[annotatedmodel.Declare](), f.For[annotatedmodel.Reference]()
	spec := f.Pass(InitialRecordContext,
		program.Build(second.MakeProgram, program.Child[lean.List[string]](annotatedmodel.Program.UseEntries)),
		declaration.Field(annotatedmodel.Declare.UseName),
		reference.Field(annotatedmodel.Reference.UseName),
	)
	ctx := desugarContext()
	ctx.Dependencies["annotated"] = specgen.StageLocation{ImportPath: reflect.TypeFor[annotatedmodel.Program]().PkgPath()}
	ctx.Dependencies["second"] = specgen.StageLocation{ImportPath: reflect.TypeFor[second.Program]().PkgPath()}
	if _, err := specgen.Render(spec, ctx); err == nil || !strings.Contains(err.Error(), "string") {
		t.Fatalf("expected a list element type diagnostic, got %v", err)
	}
}

func TestLowerNestedBuildAndCallWithDependencies(t *testing.T) {
	f := gosetta.IR().LoweringFactory[int64](desugarGrammar(), desugarIR())
	table := symbols.Spec()
	index := declared.Spec()
	literal := f.For[surface.Literal]()
	group := f.For[surface.Group]()
	unless := f.For[surface.Unless]()
	spec := f.Pass(mapping.InitialContext,
		literal.Build(core.MakeNot,
			literal.Build(core.MakeValue, literal.Call(mapping.LiteralWithDependencies,
				literal.TableValue(table),
				literal.IndexValue(index),
				literal.Field(surface.Literal.UseText),
			)),
		),
		group.Child[core.Expr](surface.Group.UseInner),
		unless.Child[core.Expr](surface.Unless.UseBody),
	)
	ctx := desugarContext()
	ctx.Dependencies["declared"] = specgen.StageLocation{ImportPath: reflect.TypeFor[declaredmodel.AttributeIndex]().PkgPath()}
	files, err := specgen.Render(spec, ctx)
	if err != nil {
		t.Fatal(err)
	}
	source := files[0].Source
	call := strings.Index(source, "LiteralWithDependencies(context,Input0,Input1,node.Text)")
	inner := strings.Index(source, ".MakeValue(")
	outer := strings.Index(source, ".MakeNot(")
	if call < 0 || inner <= call || outer <= inner {
		t.Fatal(source)
	}
}

func InitialRecordContext(annotatedmodel.Program) struct{} { return struct{}{} }
