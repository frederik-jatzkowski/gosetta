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
defaultTargets = ["Proofs"]
moreLeanArgs = ["-DwarningAsError=true"]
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
)

func main() {
 if err := pipeline.Spec().Generate(); err != nil { log.Fatal(err) }
}
`,
		"generateast/main.go": `//go:build gosetta

package main

import (
	"log"
	"example.test/compiler/ast"
)

func main() {
	if err := ast.Spec().Generate(); err != nil { log.Fatal(err) }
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
	if node.Value == 1 {
		return lean.Err[bool](lean.Cons(build.Diagnostic{Stage:"check", Code:"check.first", Message:"first", Span:lean.None[build.SourceSpan](), Detail: 7}, build.Diagnostics{}))
	}
	if node.Value == 2 {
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

type NumberToken struct { Value int64 }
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
	"example.test/compiler/check"
	"example.test/compiler/defs"
)

func main() {
	if err := check.Spec().Generate(); err != nil { log.Fatal(err) }
	if err := defs.Spec().Generate(); err != nil { log.Fatal(err) }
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
	link := func(value int64) ast.Link {
		return ast.NewLinkMore(ast.More{Tree:ast.NewTreeLeaf(ast.Leaf{Value:value})})
	}
	input := ast.NewTreeBranch(ast.Branch{Left:link(1), Right:link(2)})
	result := Run(input)
	failure := lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), "", func(d build.Diagnostic, _ string) string { if d.Detail != 7 { t.Fatalf("diagnostic detail = %d", d.Detail) }; return d.Message })
 if failure != "first" {
		t.Fatalf("got %+v", failure)
	}
}
`,
		"Proof.lean": `import pipeline.pass_gen

open GoLean.«example.test/compiler/ast»
open Gosetta.«example.test/compiler/pipeline»

def leafLink (value : Int64) : Link := .More (.mk (.Leaf (.mk value [])))

theorem firstFailure :
    Run .mk (Tree.Branch (.mk (leafLink 1) (leafLink 2)))
      = .error [⟨[99, 104, 101, 99, 107], [99, 104, 101, 99, 107, 46, 102, 105, 114, 115, 116], [102, 105, 114, 115, 116], none, 7⟩] := by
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
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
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
	run(workspace, "go", "run", "-tags=gosetta", "./generate")
	run(workspace, "go", "run", "-tags=gosetta", "./generatepipeline")
	run(workspace, "go", "test", "./check")
	run(workspace, "go", "test", "./defs")
	run(workspace, "go", "tool", "go-lean", "transpile", "./...")
	run(workspace, "lake", "build")
}
