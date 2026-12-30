//go:build gosetta

package gosetta

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
		"generatepipeline/main.go": `//go:build gosetta

package main

import (
 "log"
 "example.test/compiler/pipeline"
 "example.test/compiler/collectpipeline"
 "example.test/compiler/abstractpipeline"
 "example.test/compiler/nestedabstract"
)

func main() {
 if err := pipeline.Spec().Generate(); err != nil { log.Fatal(err) }
 if err := collectpipeline.Spec().Generate(); err != nil { log.Fatal(err) }
 if err := abstractpipeline.Spec().Generate(); err != nil { log.Fatal(err) }
 if err := nestedabstract.Spec().Generate(); err != nil { log.Fatal(err) }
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
		"generateast/main.go": `//go:build gosetta

package main

import (
	"log"
	"example.test/compiler/ast"
	"example.test/compiler/listast"
	"example.test/compiler/spanir"
)

func main() {
	if err := ast.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := listast.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := spanir.Spec().Generate(); err != nil { log.Fatal(err) }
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
		"abstractcheck/spec.go": `//go:build gosetta
package abstractcheck
import (
 "example.test/compiler/listast"
 "example.test/compiler/abstractcheck/model"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.ValidationSpec {
 f := gosetta.Passes().ValidationFactory(listast.WholeSpec())
 return f.CollectingPass(f.Check(model.Check)).Abstract()
}
`,
		"abstractcheck/model/check.go": `package model
import (
 "example.test/compiler/listast"
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)
func Check(input listast.Program) lean.Result[bool, build.Diagnostics] {
 if input.Items.IsEmpty() { return lean.Err[bool](build.Diagnostics{}) }
 return lean.Ok[bool, build.Diagnostics](true)
}
`,
		"abstractlower/spec.go": `//go:build gosetta
package abstractlower
import (
 "example.test/compiler/listast"
 "example.test/compiler/abstractlower/model"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.LowerSpec {
 f := gosetta.IR().LoweringFactory[model.Context](listast.WholeSpec(), listast.Spec())
 return f.Pass(model.Initialize, f.For[listast.Program]().Compute(model.Lower)).Abstract()
}
`,
		"abstractlower/model/lower.go": `package model
import (
 "example.test/compiler/listast"
 "example.test/compiler/build"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)
type Context struct{}
func Initialize(listast.Program) Context { return Context{} }
func Lower(Context, listast.Program) lean.Result[listast.Program, build.Diagnostics] {
 return lean.Ok[listast.Program, build.Diagnostics](listast.Program{})
}
`,
		"abstractpipeline/spec.go": `//go:build gosetta
package abstractpipeline
import (
 "example.test/compiler/build"
 "example.test/compiler/abstractcheck"
 "example.test/compiler/abstractlower"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
 return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(abstractcheck.Spec(), abstractlower.Spec())
}
`,
		"nestedabstract/spec.go": `//go:build gosetta
package nestedabstract
import (
 "example.test/compiler/build"
 "example.test/compiler/abstractpipeline"
 "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)
func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
 return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(abstractpipeline.Spec())
}
`,
		"nestedabstract/pipeline_test.go": `package nestedabstract
import (
 "testing"
 "example.test/compiler/build"
 "example.test/compiler/listast"
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
)
func TestAbstractPipeline(t *testing.T) {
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
		"generate/main.go": `//go:build gosetta

package main

import (
	"log"
	"os"
	"path/filepath"
	"example.test/compiler/check"
	"example.test/compiler/collect"
	"example.test/compiler/defs"
	"example.test/compiler/listcheck"
	"example.test/compiler/spanlower"
 "example.test/compiler/abstractcheck"
 "example.test/compiler/abstractlower"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
)

func main() {
	if err := check.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := collect.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := defs.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := spanlower.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := listcheck.Spec().Generate(); err != nil { log.Fatal(err) }
 if err := abstractcheck.Spec().Generate(); err != nil { log.Fatal(err) }
 if err := abstractlower.Spec().Generate(); err != nil { log.Fatal(err) }
	// Render the GoLean-modeled walker through the generator fixture boundary.
	files, err := specgen.Render(listcheck.Spec(), specgen.Context{
		StageLocation: specgen.StageLocation{Package:"listcheck", ImportPath:"example.test/compiler/listcheck"},
		Dependencies: map[string]specgen.StageLocation{"ast":{ImportPath:"example.test/compiler/listast"}},
	})
	if err != nil { log.Fatal(err) }
	for _, file := range files {
		if err := os.WriteFile(filepath.Join("listcheck", file.Filename), []byte(file.Source), 0644); err != nil { log.Fatal(err) }
	}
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
		"Proof.lean": `import pipeline.pass_gen
import collectpipeline.pass_gen
import listcheck
import pass_gen
import nestedabstract.pass_gen
import spanlower.pass_gen

open GoLean.«example.test/compiler/ast»
open Gosetta.«example.test/compiler/pipeline»

def leafLink (value : List UInt8) : Link := .More (.mk (.Leaf (.mk value [] none)) none)

theorem firstFailure :
    Run .mk (Tree.Branch (.mk (leafLink [49]) (leafLink [50]) none))
      = .error [⟨[99, 104, 101, 99, 107], [99, 104, 101, 99, 107, 46, 102, 105, 114, 115, 116], [102, 105, 114, 115, 116], none, 7⟩] := by
  rfl

def expectedDiagnostic (code : UInt8) (detail : UInt64) : GoLean.«example.test/compiler/build».Diagnostic :=
  ⟨[99, 111, 108, 108, 101, 99, 116], [code], [],
    some ⟨[102, 105, 120, 116, 117, 114, 101], detail, detail + 1⟩, detail⟩

theorem allFindings :
    Gosetta.«example.test/compiler/collectpipeline».Run .mk (Tree.Branch (.mk (leafLink [49]) (leafLink [50]) none))
      = .error [expectedDiagnostic 97 1, expectedDiagnostic 98 2, expectedDiagnostic 99 3,
          expectedDiagnostic 100 4, expectedDiagnostic 101 5] := by
  rfl

theorem emptyFailure :
    Gosetta.«example.test/compiler/collect».Run (.Leaf (.mk [51] [] none)) = .error [] := by
  rfl

theorem validTree :
    Gosetta.«example.test/compiler/collect».Run (.Leaf (.mk [48] [] none)) = .ok (.Leaf (.mk [48] [] none)) := by
  rfl

open GoLean.«example.test/compiler/spanir» in
theorem loweringSelectsSpans (value left right branch : Option GoLean.«example.test/compiler/build».SourceSpan) :
    Gosetta.«example.test/compiler/spanlower».Run
      (.Branch (.mk (.More (.mk (.Leaf (.mk [55] [] value)) left)) (.End (.mk right)) branch)) =
      .ok (.Pair (.mk branch (.Scalar (.mk [55])) (.Empty (.mk right)))) := by
  rfl

theorem listFindings :
    GoLean.«example.test/compiler/listcheck».Run ⟨[⟨1⟩, ⟨2⟩]⟩ =
      .error [⟨[], [], [], none, 1⟩, ⟨[], [], [], none, 2⟩] := by
  rfl

theorem listModelFindings :
    Gosetta.«example.test/compiler/listcheck».Run ⟨[⟨1⟩, ⟨2⟩]⟩ =
      .error [⟨[], [], [], none, 1⟩, ⟨[], [], [], none, 2⟩] := by
  rfl

open GoLean.«example.test/compiler/listast» in
theorem abstractComposition :
    Gosetta.«example.test/compiler/nestedabstract».Run .mk
      ⟨fun input => .ok input, by intro input output h; cases h; rfl⟩
      ⟨fun _ => .ok ⟨[]⟩⟩ ⟨[⟨1⟩]⟩ = .ok ⟨[]⟩ := by
  rfl

open GoLean.«example.test/compiler/listast» in
theorem abstractFailure :
    Gosetta.«example.test/compiler/nestedabstract».Run .mk
      ⟨fun _ => .error [], by intro input output h; cases h⟩
      ⟨fun _ => .ok ⟨[]⟩⟩ ⟨[⟨1⟩]⟩ = .error [] := by
  rfl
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
	files["go.mod"] = strings.Replace(files["go.mod"], "module github.com/frederik-jatzkowski/gosetta", "module example.test/compiler", 1) +
		fmt.Sprintf("\nrequire github.com/frederik-jatzkowski/gosetta v0.0.0\nreplace github.com/frederik-jatzkowski/gosetta => %q\n", filepath.ToSlash(repo))
	// This fixture lives under the module path so its generator can use internal/specgen.
	const fixtureModule = "github.com/frederik-jatzkowski/gosetta/validationfixture"
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.ReplaceAll(content, "example.test/compiler", fixtureModule)), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(workspace, program string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), program, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOWORK="+workspace)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", program, args, err, output)
		}
	}
	workspace := "off"
	run(workspace, "go", "run", "-tags=gosetta", "./generateast")
	run(workspace, "go", "tool", "go-lean", "generate", "./ast")
	run(workspace, "go", "tool", "go-lean", "generate", "./spanir")
	run(workspace, "go", "run", "-tags=gosetta", "./generate")
	run(workspace, "go", "run", "-tags=gosetta", "./generatepipeline")
	run(workspace, "go", "test", "./check")
	run(workspace, "go", "test", "./collect")
	run(workspace, "go", "test", "./defs")
	run(workspace, "go", "test", "./spanlower")
	run(workspace, "go", "test", "./nestedabstract")
	run(workspace, "go", "tool", "go-lean", "transpile", "./...")
	run(workspace, "lake", "build")
}
