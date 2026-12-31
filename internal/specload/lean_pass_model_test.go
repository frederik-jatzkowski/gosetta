package specload_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
	"github.com/frederik-jatzkowski/gosetta/internal/specload"
)

func TestMutualLeanValidation(t *testing.T) {
	root := t.TempDir()
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"lean-toolchain": "leanprover/lean4:v4.36.0\n",
		"lakefile.toml": `name = "mutualFixture"
defaultTargets = ["Proofs", "ListChecks", "Build"]
moreLeanArgs = ["-DwarningAsError=true"]
[[lean_lib]]
name = "ListChecks"
srcDir = "listcheck"
roots = [
  # BEGIN go-lean managed roots
  # END go-lean managed roots
]
[[lean_lib]]
name = "Build"
srcDir = "build"
roots = [
  # BEGIN go-lean managed roots
  # END go-lean managed roots
]
[[lean_lib]]
name = "Proofs"
srcDir = "."
roots = [
  'Proof',
  # BEGIN go-lean managed roots
  # END go-lean managed roots
]
`,
		"build/build.go": `package build

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type Settings struct{}
type SourceSpan struct { Path string; Start uint; End uint }
type Diagnostic struct {
 Stage string
 Code string
 Message string
 Span lean.Option[SourceSpan]
 Detail uint
}
type Diagnostics = lean.List[Diagnostic]

//golean:export
func NewDiagnostic(stage, code, message string, span lean.Option[SourceSpan]) Diagnostic {
 return Diagnostic{Stage: stage, Code: code, Message: message, Span: span, Detail: 0}
}
`,
		"build/types.go": `//go:build gosetta

package build

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

func Types() gosetta.CompilerTypes[Settings, Diagnostic, SourceSpan] {
 return gosetta.NewCompilerTypes[Settings](NewDiagnostic)
}
`,
		"pipeline/spec.go": `//go:build gosetta

package pipeline

import (
 "example.test/compiler/build"
 "example.test/compiler/check"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
 return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(check.Spec())
}
`,

		"collectpipeline/spec.go": `//go:build gosetta

package collectpipeline

import (
 "example.test/compiler/build"
 "example.test/compiler/check"
 "example.test/compiler/collect"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
 return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(collect.Spec(), check.Spec())
}
`,

		"listast/spec.go": `//go:build gosetta

package listast

import (
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
 f := gosetta.IR().Factory(build.Types())
 root, item := f.Sort("Program"), f.Sort("Item")
 return f.Spec(root, f.Record(root, f.ListField("Items", item)), f.Record(item, f.Field[uint]("Value")))
}

func WholeSpec() *gosetta.IRSpec {
 f := gosetta.IR().Factory(build.Types())
 root := f.Sort("Program")
 return f.Spec(root, f.Record(root))
}
`,
		"spanir/spec.go": `//go:build gosetta

package spanir

import (
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
 f := gosetta.IR().Factory(build.Types())
 node := f.Sort("Node")
 return f.Spec(node, f.Enum(node,
  f.Variant("Scalar", f.Field[string]("Value")),
  f.Variant("Empty", f.Span()),
  f.Variant("Pair", f.Span(), f.SortField("Left", node), f.SortField("Right", node)),
 ))
}
`,
		"spanlower/spec.go": `//go:build gosetta

package spanlower

import (
 "example.test/compiler/ast"
 "example.test/compiler/build"
 "example.test/compiler/spanir"
 "example.test/compiler/spanlower/model"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
 f := gosetta.IR().LoweringFactory[spanlowermodel.Context](ast.Spec(), spanir.Spec())
 leaf, branch := f.For[ast.Leaf](), f.For[ast.Branch]()
 end, more := f.For[ast.End](), f.For[ast.More]()
 return f.Pass(spanlowermodel.InitialContext,
  leaf.Build(spanir.MakeScalar, leaf.Field(ast.Leaf.UseValue)),
  branch.Build(spanir.MakePair,
   branch.Field(ast.Branch.UseSpan),
   branch.Child[spanir.Node](ast.Branch.UseLeft),
   branch.Child[spanir.Node](ast.Branch.UseRight)),
  end.Build(spanir.MakeEmpty, end.Field[lean.Option[build.SourceSpan]](ast.End.UseSpan)),
  more.Child[spanir.Node](ast.More.UseTree),
 )
}
`,
		"spanlower/model/helpers.go": `package spanlowermodel

import "example.test/compiler/ast"

type Context struct{}

//golean:export
func InitialContext(_ ast.Tree) Context { return Context{} }
`,
		"spanlower/pass_test.go": `package spanlower

import (
 "testing"
 "example.test/compiler/ast"
 "example.test/compiler/build"
 "example.test/compiler/spanir"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func TestSpans(t *testing.T) {
 span := func(start, end uint) lean.Option[build.SourceSpan] { return lean.Some(build.SourceSpan{Start: start, End: end}) }
 left := ast.NewLinkMore(ast.More{Tree: ast.NewTreeLeaf(ast.Leaf{Value: "7", Span: span(2, 3)}), Span: span(1, 3)})
 right := ast.NewLinkEnd(ast.End{Span: span(4, 5)})
 result := Run(ast.NewTreeBranch(ast.Branch{Left: left, Right: right, Span: span(0, 5)}))
 pair, ok := result.Value().UnwrapOr(spanir.Node{}).Case().(spanir.Pair)
 if !ok || pair.Span != span(0, 5) || pair.Right.Case().(spanir.Empty).Span != span(4, 5) || pair.Left.Case().(spanir.Scalar).Value != "7" {
  t.Fatalf("got %+v", result)
 }
}
`,
		"opaquecheck/spec.go": `//go:build gosetta
package opaquecheck
import (
 "example.test/compiler/listast"
 "example.test/compiler/opaquecheck/model"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.ValidationSpec {
 f := gosetta.Passes().ValidationFactory(listast.WholeSpec())
 return f.CollectingPass(f.Check(model.Check))
}
`,
		"opaquecheck/model/check.go": `package model
import (
 "example.test/compiler/listast"
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)
//golean:opaque
func Check(input listast.Program) lean.Result[bool, build.Diagnostics] {
 if input.Items.IsEmpty() { return lean.Err[bool](build.Diagnostics{}) }
 return lean.Ok[bool, build.Diagnostics](true)
}
`,
		"opaquelower/spec.go": `//go:build gosetta
package opaquelower
import (
 "example.test/compiler/listast"
 "example.test/compiler/opaquelower/model"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.LowerSpec {
 f := gosetta.IR().LoweringFactory[model.Context](listast.WholeSpec(), listast.Spec())
 return f.Pass(model.Initialize, f.For[listast.Program]().Compute(model.Lower))
}
`,
		"opaquelower/model/lower.go": `package model
import (
 "example.test/compiler/listast"
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)
type Context struct{}
//golean:export
func Initialize(listast.Program) Context { return Context{} }
//golean:opaque
func Lower(Context, listast.Program) lean.Result[listast.Program, build.Diagnostics] {
 return lean.Ok[listast.Program, build.Diagnostics](listast.Program{})
}
`,
		"opaquepipeline/spec.go": `//go:build gosetta
package opaquepipeline
import (
 "example.test/compiler/build"
 "example.test/compiler/opaquecheck"
 "example.test/compiler/opaquelower"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
 return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(opaquecheck.Spec(), opaquelower.Spec())
}
`,
		"nestedopaque/spec.go": `//go:build gosetta
package nestedopaque
import (
 "example.test/compiler/build"
 "example.test/compiler/opaquepipeline"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
 return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(opaquepipeline.Spec())
}
`,
		"nestedopaque/pipeline_test.go": `package nestedopaque
import (
 "testing"
 "example.test/compiler/build"
 "example.test/compiler/listast"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)
func TestOpaquePipeline(t *testing.T) {
 input := listast.Program{Items: lean.Cons(listast.Item{Value: 1}, lean.List[listast.Item]{})}
 result := Run(build.Settings{}, input)
 if !result.IsOk() || !result.Value().UnwrapOr(input).Items.IsEmpty() { t.Fatal(result) }
 if Run(build.Settings{}, listast.Program{}).IsOk() { t.Fatal("expected validation failure") }
}
`,
		"listcheck/model/helpers.go": `package listcheckmodel

import (
 "example.test/compiler/build"
 "example.test/compiler/listast"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

//golean:export
func Check(item listast.Item) lean.Result[bool, build.Diagnostics] {
 return lean.Err[bool](lean.Cons(build.Diagnostic{Stage:"", Code:"", Message:"", Span:lean.None[build.SourceSpan](), Detail:item.Value}, build.Diagnostics{}))
}
`,
		"listcheck/spec.go": `//go:build gosetta

package listcheck

import (
 "example.test/compiler/listast"
 "example.test/compiler/listcheck/model"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
 f := gosetta.Passes().ValidationFactory(listast.Spec())
 return f.CollectingPass(f.Check(listcheckmodel.Check))
}
`,
		"check/model/helpers.go": `package checkmodel

import (
	"example.test/compiler/ast"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
 "example.test/compiler/build"
)

//golean:export
func Check(node ast.Leaf) lean.Result[bool, build.Diagnostics] {
	if node.Value == "1" {
		return lean.Err[bool](lean.Cons(build.Diagnostic{Stage:"check", Code:"check.first", Message:"first", Span:lean.None[build.SourceSpan](), Detail: 7}, build.Diagnostics{}))
	}
	if node.Value == "2" {
		return lean.Err[bool](lean.Cons(build.Diagnostic{Stage:"check", Code:"check.second", Message:"second", Span:lean.None[build.SourceSpan](), Detail: 7}, build.Diagnostics{}))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}
`,
		"ast/spec.go": `//go:build gosetta

package ast

import (
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
 "example.test/compiler/build"
)

type NumberToken struct { Value string }
type NameToken struct { Name string }
func (NumberToken) Kind() int { return 1 }
func (NameToken) Kind() int { return 2 }
type BranchToken struct{}
type EndToken struct{}
type MoreToken struct{}
func (BranchToken) Kind() int { return 3 }
func (EndToken) Kind() int { return 4 }
func (MoreToken) Kind() int { return 5 }

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	tree, link := f.NonTerminal("Tree"), f.NonTerminal("Link")
	return f.Spec(tree, f.Productions(
		f.Production(tree, "Leaf", f.Payload[NumberToken]("Value"), f.Payload[NameToken]("Name")),
		f.Production(tree, "Branch", f.Term[BranchToken](), f.Child(link, "Left"), f.Child(link, "Right")),
		f.Production(link, "End", f.Term[EndToken]()),
		f.Production(link, "More", f.Term[MoreToken](), f.Child(tree, "Tree")),
	))
}
`,
		"check/spec.go": `//go:build gosetta

package check

import (
	"example.test/compiler/ast"
	"example.test/compiler/check/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(ast.Spec())
	return f.Pass(f.Check(checkmodel.Check))
}
`,
		"collect/spec.go": `//go:build gosetta

package collect

import (
 "example.test/compiler/ast"
 "example.test/compiler/build"
 "example.test/compiler/collect/model"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
 f := gosetta.Passes().ValidationFactory(ast.Spec())
 return f.CollectingPass(
  f.Check(collectmodel.Leaf),
  f.Check[ast.Leaf, bool, build.Diagnostic](collectmodel.Second),
  f.Check(collectmodel.Branch),
 )
}
`,
		"collect/model/helpers.go": `package collectmodel

import (
 "example.test/compiler/ast"
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func findings(code string, detail uint, tail build.Diagnostics) build.Diagnostics {
 return lean.Cons(build.Diagnostic{Stage:"collect", Code:code, Message:"", Span:lean.Some(build.SourceSpan{Path:"fixture", Start:detail, End:detail+1}), Detail:detail}, tail)
}

//golean:export
func Leaf(node ast.Leaf) lean.Result[bool, build.Diagnostics] {
 if node.Value == "1" { return lean.Err[bool](findings("a", 1, findings("b", 2, build.Diagnostics{}))) }
 if node.Value == "2" { return lean.Err[bool](findings("d", 4, build.Diagnostics{})) }
 if node.Value == "3" { return lean.Err[bool](build.Diagnostics{}) }
 return lean.Ok[bool, build.Diagnostics](true)
}

//golean:export
func Second(node ast.Leaf) lean.Result[bool, build.Diagnostics] {
 if node.Value == "1" { return lean.Err[bool](findings("c", 3, build.Diagnostics{})) }
 return lean.Ok[bool, build.Diagnostics](true)
}

//golean:export
func Branch(_ ast.Branch) lean.Result[bool, build.Diagnostics] {
 return lean.Err[bool](findings("e", 5, build.Diagnostics{}))
}
`,
		"defs/spec.go": `//go:build gosetta

package defs

import (
	"example.test/compiler/ast"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())
	return f.Pass(f.Declarations(f.Declare(ast.Leaf.UseName, f.VisibleAfter[ast.Leaf]())),
		f.Scopes(f.ShadowingScope[ast.Branch]()))
}
`,

		"check/check_test.go": `package check

import (
	"testing"
	"example.test/compiler/ast"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
 "example.test/compiler/build"
)

func TestFirstFailure(t *testing.T) {
	link := func(value string) ast.Link {
		return ast.NewLinkMore(ast.More{Tree:ast.NewTreeLeaf(ast.Leaf{Value:value})})
	}
	input := ast.NewTreeBranch(ast.Branch{Left:link("1"), Right:link("2")})
	result := Run(input)
	failure := lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), "", func(d build.Diagnostic, _ string) string { if d.Detail != 7 { t.Fatalf("diagnostic detail = %d", d.Detail) }; return d.Message })
 if failure != "first" {
		t.Fatalf("got %+v", failure)
	}
}
`,
		"collect/collect_test.go": `package collect_test

import (
 "reflect"
 "testing"
 "example.test/compiler/ast"
 "example.test/compiler/build"
 "example.test/compiler/collect"
 "example.test/compiler/collectpipeline"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func leaf(value string) ast.Tree { return ast.NewTreeLeaf(ast.Leaf{Value:value}) }

func TestCollecting(t *testing.T) {
 input := ast.NewTreeBranch(ast.Branch{
  Left:ast.NewLinkMore(ast.More{Tree:leaf("1")}),
  Right:ast.NewLinkMore(ast.More{Tree:leaf("2")}),
 })
 assertFindings := func(failure lean.Option[build.Diagnostics]) {
  t.Helper()
  if !failure.IsSome() { t.Fatal("expected failure") }
  got := lean.FoldList(failure.UnwrapOr(build.Diagnostics{}), []build.Diagnostic{}, func(d build.Diagnostic, all []build.Diagnostic) []build.Diagnostic { return append(all, d) })
  var want []build.Diagnostic
  for i, code := range []string{"a", "b", "c", "d", "e"} {
   detail := uint(i+1)
   want = append(want, build.Diagnostic{Stage:"collect", Code:code, Span:lean.Some(build.SourceSpan{Path:"fixture", Start:detail, End:detail+1}), Detail:detail})
  }
  if !reflect.DeepEqual(got, want) { t.Fatalf("got %+v, want %+v", got, want) }
 }
 assertFindings(collect.Run(input).Error())
 assertFindings(collectpipeline.Run(build.Settings{}, input).Error())
}

func TestSuccessAndEmptyFailure(t *testing.T) {
 input := leaf("0")
 result := collect.Run(input)
 if !result.IsOk() || !reflect.DeepEqual(result.Value().UnwrapOr(ast.Tree{}), input) { t.Fatal(result) }
 failed := collect.Run(leaf("3")).Error()
 if !failed.IsSome() || !reflect.DeepEqual(failed.UnwrapOr(build.Diagnostics{}), build.Diagnostics{}) { t.Fatal(failed) }
}
`,
		"Proof.lean": `import pipeline.pipeline
import collectpipeline.collectpipeline
import listcheck
import nestedopaque.nestedopaque
import spanlower.spanlower

open GoLean.«example.test/compiler/ast»
open GoLean.«example.test/compiler/pipeline»

def leafLink (value : List UInt8) : Link := .More (.mk (.Leaf (.mk value [] none)) none)

theorem firstFailure :
    Run .mk (Tree.Branch (.mk (leafLink [49]) (leafLink [50]) none))
      = .error [⟨[99, 104, 101, 99, 107], [99, 104, 101, 99, 107, 46, 102, 105, 114, 115, 116], [102, 105, 114, 115, 116], none, 7⟩] := by
  cbv

def expectedDiagnostic (code : UInt8) (detail : UInt64) : GoLean.«example.test/compiler/build».Diagnostic :=
  ⟨[99, 111, 108, 108, 101, 99, 116], [code], [],
    some ⟨[102, 105, 120, 116, 117, 114, 101], detail, detail + 1⟩, detail⟩

theorem allFindings :
    GoLean.«example.test/compiler/collectpipeline».Run .mk (Tree.Branch (.mk (leafLink [49]) (leafLink [50]) none))
      = .error [expectedDiagnostic 97 1, expectedDiagnostic 98 2, expectedDiagnostic 99 3,
          expectedDiagnostic 100 4, expectedDiagnostic 101 5] := by
  cbv

theorem emptyFailure :
    GoLean.«example.test/compiler/collect».Run (.Leaf (.mk [51] [] none)) = .error [] := by
  cbv

theorem validTree :
    GoLean.«example.test/compiler/collect».Run (.Leaf (.mk [48] [] none)) = .ok (.Leaf (.mk [48] [] none)) := by
  cbv

open GoLean.«example.test/compiler/spanir» in
theorem loweringSelectsSpans (value left right branch : Option GoLean.«example.test/compiler/build».SourceSpan) :
    GoLean.«example.test/compiler/spanlower».Run
      (.Branch (.mk (.More (.mk (.Leaf (.mk [55] [] value)) left)) (.End (.mk right)) branch)) =
      .ok (.Pair (.mk branch (.Scalar (.mk [55])) (.Empty (.mk right)))) := by
  cbv

theorem listFindings :
    GoLean.«example.test/compiler/listcheck».Run ⟨[⟨1⟩, ⟨2⟩]⟩ =
      .error [⟨[], [], [], none, 1⟩, ⟨[], [], [], none, 2⟩] := by
  cbv

local notation "Check" => GoLean.«example.test/compiler/opaquecheck/model».Check
local notation "Lower" => GoLean.«example.test/compiler/opaquelower/model».Lower

theorem opaqueComposition (checked : Check ⟨[⟨1⟩]⟩ = .ok true) (lowered : ∀ context, Lower context ⟨[⟨1⟩]⟩ = .ok ⟨[]⟩) :
    GoLean.«example.test/compiler/nestedopaque».Run .mk ⟨[⟨1⟩]⟩ = .ok ⟨[]⟩ := by
  have check : GoLean.«example.test/compiler/opaquecheck».Run ⟨[⟨1⟩]⟩ = .ok ⟨[⟨1⟩]⟩ := by cbv; rw [checked]; rfl
  have lower : GoLean.«example.test/compiler/opaquelower».Run ⟨[⟨1⟩]⟩ = .ok ⟨[]⟩ := by cbv; rw [lowered]; rfl
  simp [GoLean.«example.test/compiler/nestedopaque».Run, GoLean.«example.test/compiler/nestedopaque».RunTracked, GoLean.«example.test/compiler/opaquepipeline».RunTracked, check, lower, Except.toOption]

theorem opaqueFailure (checked : Check ⟨[⟨1⟩]⟩ = .error []) :
    GoLean.«example.test/compiler/nestedopaque».Run .mk ⟨[⟨1⟩]⟩ = .error [] := by
  have check : GoLean.«example.test/compiler/opaquecheck».Run ⟨[⟨1⟩]⟩ = .error [] := by
    cbv
    rw [checked]
    cbv
    rw [checked]
    rfl
  simp [GoLean.«example.test/compiler/nestedopaque».Run, GoLean.«example.test/compiler/nestedopaque».RunTracked, GoLean.«example.test/compiler/opaquepipeline».RunTracked, check, Except.toOption]
`,
		"defs/defs_test.go": `package defs

import (
	"testing"

	"example.test/compiler/ast"
	"example.test/compiler/defs/model"
)

func TestMutualDefinitions(t *testing.T) {
	left := ast.NewLinkMore(ast.More{Tree: ast.NewTreeLeaf(ast.Leaf{Name: "left"})})
	right := ast.NewLinkMore(ast.More{Tree: ast.NewTreeLeaf(ast.Leaf{Name: "right"})})
	result := Run(ast.NewTreeBranch(ast.Branch{Left: left, Right: right}))
	table, ok := result.Value().UnwrapOr(defsmodel.DefTable{}), result.IsOk()
	first := table.Lookup(defsmodel.Key{ID: 0}).UnwrapOr(defsmodel.Binding{})
	second := table.Lookup(defsmodel.Key{ID: 1}).UnwrapOr(defsmodel.Binding{})
	if !ok || first.Name != "left" || second.Name != "right" {
		t.Fatalf("unexpected definition order: %+v, %+v", first, second)
	}
}
`,
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		content, err := os.ReadFile(filepath.Join(repo, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(content)
	}
	// The fixture uses the go-lean of this checkout, which a workspace may replace.
	golean, err := exec.CommandContext(t.Context(), "go", "list", "-m", "-f", "{{.Dir}}", "github.com/frederik-jatzkowski/go-lean").Output()
	if err != nil {
		t.Fatal(err)
	}
	files["go.mod"] = strings.Replace(files["go.mod"], "module github.com/frederik-jatzkowski/gosetta", "module example.test/compiler", 1) +
		fmt.Sprintf("\nrequire github.com/frederik-jatzkowski/gosetta v0.0.0\nreplace github.com/frederik-jatzkowski/gosetta => %q\nreplace github.com/frederik-jatzkowski/go-lean => %q\n",
			filepath.ToSlash(repo), filepath.ToSlash(strings.TrimSpace(string(golean))))
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOWORK", "off")
	module, changes, err := specload.Plan(root, "./...")
	if err != nil {
		t.Fatal(err)
	}
	if err := gowriter.Apply(module, changes); err != nil {
		t.Fatal(err)
	}
	if _, changes, err = specload.Plan(root, "./..."); err != nil || len(changes) != 0 {
		t.Fatalf("a second run changes %v, %v", changes, err)
	}
	run := func(program string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), program, args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", program, args, err, output)
		}
	}
	run("go", "test", "./...")
	run("go", "tool", "go-lean", "transpile", "./...")
	run("lake", "build")
}
