package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

const lakefile = `name = "example"
[[lean_lib]]
name = "Example"
srcDir = "."
roots = [
  # BEGIN go-lean managed roots
  # END go-lean managed roots
]
`

var project = map[string]string{
	"lakefile.toml": lakefile,
	"build/build.go": `package build

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type Settings struct{}
type Span struct { Path string; Start, End uint }
type Diagnostic struct { Stage, Code, Message string; Span lean.Option[Span] }
type Diagnostics = lean.List[Diagnostic]

func NewDiagnostic(stage, code, message string, span lean.Option[Span]) Diagnostic {
	return Diagnostic{Stage: stage, Code: code, Message: message, Span: span}
}
`,
	"build/types.go": `//go:build gosetta

package build

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

func Types() gosetta.CompilerTypes[Settings, Diagnostic, Span] {
	return gosetta.NewCompilerTypes[Settings](NewDiagnostic)
}
`,
	"mode/mode.go": `//golean:generate:enum Mode { Fast default, Slow }
package mode

type Fast struct{}
type Slow struct{}
`,
	"tree/spec.go": `//go:build gosetta

package tree

import (
	"example.test/compiler/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Field[uint]("Value")))
}
`,
	"check/model/check.go": `package checkmodel

import (
	"example.test/compiler/build"
	"example.test/compiler/tree"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func Check(tree.Program) lean.Result[bool, build.Diagnostics] {
	return lean.Ok[bool, build.Diagnostics](true)
}
`,
	"check/spec.go": `//go:build gosetta

package check

import (
	"example.test/compiler/check/model"
	"example.test/compiler/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(tree.Spec())
	return f.Pass(f.Check(checkmodel.Check))
}
`,
}

type fixture struct {
	*testing.T
	root string
}

func newFixture(t *testing.T) fixture {
	// The fixture uses the go-lean of this checkout, which a workspace may replace.
	golean, err := exec.CommandContext(t.Context(), "go", "list", "-m", "-f", "{{.Dir}}", "github.com/frederik-jatzkowski/go-lean").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{t, t.TempDir()}
	for name, content := range project {
		f.write(name, content)
	}
	mod, err := os.ReadFile(filepath.Join(repo, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	f.write("go.mod", strings.Replace(string(mod), "module github.com/frederik-jatzkowski/gosetta", "module example.test/compiler", 1)+
		fmt.Sprintf("\nrequire github.com/frederik-jatzkowski/gosetta v0.0.0\nreplace github.com/frederik-jatzkowski/gosetta => %q\nreplace github.com/frederik-jatzkowski/go-lean => %q\n",
			filepath.ToSlash(repo), filepath.ToSlash(strings.TrimSpace(string(golean)))))
	sum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	f.write("go.sum", string(sum))
	return f
}

func (f fixture) write(name, content string) {
	f.Helper()
	path := filepath.Join(f.root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.Fatal(err)
	}
}

func (f fixture) replace(name, old, new string) {
	f.Helper()
	content := f.files()[name]
	if !strings.Contains(content, old) {
		f.Fatalf("%s does not contain %q", name, old)
	}
	f.write(name, strings.Replace(content, old, new, 1))
}

func (f fixture) remove(name string) {
	f.Helper()
	if err := os.Remove(filepath.Join(f.root, name)); err != nil {
		f.Fatal(err)
	}
}

func (f fixture) files() map[string]string {
	f.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(f.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(f.root, path)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		files[filepath.ToSlash(name)] = string(content)
		return err
	})
	if err != nil {
		f.Fatal(err)
	}
	return files
}

func (f fixture) run(check bool, patterns ...string) (string, error) {
	var out strings.Builder
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	err := generate(cmd, f.root, patterns, check)
	return out.String(), err
}

func (f fixture) expect(check bool, want ...string) {
	f.Helper()
	got, err := f.run(check, "./...")
	if failed := err != nil; failed != (check && len(want) != 0) {
		f.Fatal(err)
	}
	if lines := strings.Join(want, "\n"); strings.TrimSpace(got) != lines {
		f.Errorf("got:\n%s\nwant:\n%s", got, lines)
	}
}

// fails also checks that a failed run writes nothing.
func (f fixture) fails(want string) {
	f.Helper()
	before := f.files()
	_, err := f.run(false, "./...")
	if err == nil || !strings.Contains(filepath.ToSlash(err.Error()), want) {
		f.Errorf("got %v, want %q", err, want)
	}
	after := f.files()
	if len(before) != len(after) {
		f.Errorf("the failed run changed the number of files from %d to %d", len(before), len(after))
	}
	for name, content := range before {
		if after[name] != content {
			f.Errorf("the failed run changed %s", name)
		}
	}
}

func TestGenerate(t *testing.T) {
	f := newFixture(t)
	f.write("compile/spec.go", `//go:build gosetta

package compile

import (
	"example.test/compiler/build"
	"example.test/compiler/check"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(check.Spec())
}
`)
	generated := []string{"check/pass_gen.go", "compile/pass_gen.go", "compile/inspect/pass_gen.go", "mode/lean.gen.go", "tree/ir_gen.go"}
	prefixed := func(action string) []string {
		var lines []string
		for _, name := range generated {
			lines = append(lines, action+" "+name)
		}
		return lines
	}
	f.expect(true, prefixed("Missing")...)
	f.expect(false, prefixed("Created")...)
	f.expect(true)
	f.expect(false)

	f.replace("tree/ir_gen.go", "Value uint", "Value int")
	f.expect(true, "Outdated tree/ir_gen.go")
	f.expect(false, "Updated tree/ir_gen.go")

	// The other files of the packages stay.
	f.remove("check/spec.go")
	f.remove("compile/spec.go")
	f.write("mode/mode.go", "package mode\n")
	f.expect(true, "Left over check/pass_gen.go", "Left over compile/pass_gen.go", "Left over compile/inspect/pass_gen.go", "Left over mode/lean.gen.go")
	f.expect(false, "Deleted check/pass_gen.go", "Deleted compile/pass_gen.go", "Deleted compile/inspect/pass_gen.go", "Deleted mode/lean.gen.go")
	f.expect(true)
	files := f.files()
	if files["check/model/check.go"] != project["check/model/check.go"] || files["lakefile.toml"] != lakefile {
		t.Error("gosetta changed a file that it does not own")
	}
}

// unmodeled has no lakefile, and its helpers have no directive for go-lean and
// use Go that go-lean cannot model.
var unmodeled = map[string]string{
	"source/spec.go": `//go:build gosetta

package source

import (
	"example.test/compiler/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Field[string]("Text")))
}
`,
	"helpers/helpers.go": `package helpers

import (
	"strconv"

	"example.test/compiler/build"
	"example.test/compiler/numbered/model"
	"example.test/compiler/source"
	"example.test/compiler/tree"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

var reserved = map[string]bool{"nil": true}

func Check(program source.Program) lean.Result[bool, build.Diagnostics] {
	if reserved[program.Text] {
		return lean.Err[bool](lean.Cons(build.NewDiagnostic("check", "reserved", strconv.Quote(program.Text), lean.None[build.Span]()), build.Diagnostics{}))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}

func Number(program numberedmodel.Program) lean.Result[uint, build.Diagnostics] {
	value, err := strconv.ParseUint(program.Text, 0, 64)
	if err != nil {
		return lean.Err[uint](lean.Cons(build.NewDiagnostic("numbered", "number", err.Error(), lean.None[build.Span]()), build.Diagnostics{}))
	}
	return lean.Ok[uint, build.Diagnostics](uint(value))
}

type Context struct{ Offsets map[string]uint }

func Initialize(numberedmodel.Program) Context {
	return Context{Offsets: map[string]uint{"0x10": 5}}
}

func Lower(context Context, program numberedmodel.Program) lean.Result[tree.Program, build.Diagnostics] {
	return lean.Ok[tree.Program, build.Diagnostics](tree.Program{Value: program.Number + context.Offsets[program.Text]})
}
`,
	"checked/spec.go": `//go:build gosetta

package checked

import (
	"example.test/compiler/helpers"
	"example.test/compiler/source"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(source.Spec())
	return f.Pass(f.Check(helpers.Check))
}
`,
	"trim/trim.go": `package trim

import (
	"strings"

	"example.test/compiler/source"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func Trim(program source.Program) lean.Option[source.Program] {
	text := strings.TrimSpace(program.Text)
	if text == program.Text {
		return lean.None[source.Program]()
	}
	return lean.Some(source.Program{Text: text})
}
`,
	"trimmed/spec.go": `//go:build gosetta

package trimmed

import (
	"example.test/compiler/source"
	"example.test/compiler/trim"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(source.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(trim.Trim)))
}
`,
	"numbered/tree/spec.go": `//go:build gosetta

package numberedtree

import (
	"example.test/compiler/source"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[uint] {
	f := gosetta.Attributes().TreeFactory[uint]()
	return f.From(source.Spec(), "Number", f.On[source.Program]())
}
`,
	"numbered/spec.go": `//go:build gosetta

package numbered

import (
	"example.test/compiler/helpers"
	"example.test/compiler/numbered/tree"
	"example.test/compiler/source"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), source.Spec())
	return f.Pass(f.Rules(f.For[source.Program]().Compute(helpers.Number)))
}
`,
	"lowered/spec.go": `//go:build gosetta

package lowered

import (
	"example.test/compiler/helpers"
	"example.test/compiler/numbered"
	"example.test/compiler/numbered/model"
	"example.test/compiler/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[helpers.Context](numbered.Spec(), tree.Spec())
	return f.Pass(helpers.Initialize, f.For[numberedmodel.Program]().Compute(helpers.Lower))
}
`,
	"compiler/spec.go": `//go:build gosetta

package compiler

import (
	"example.test/compiler/build"
	"example.test/compiler/checked"
	"example.test/compiler/lowered"
	"example.test/compiler/numbered"
	"example.test/compiler/trimmed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.Pipelines().PipelineFactory(build.Types())
	return f.Pipeline(checked.Spec(), trimmed.Spec(), numbered.Spec(), lowered.Spec())
}
`,
	"main.go": `package main

import (
	"fmt"

	"example.test/compiler/build"
	"example.test/compiler/compiler"
	"example.test/compiler/source"
	"example.test/compiler/tree"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func main() {
	for _, text := range []string{" 0x10 ", "nil", "x"} {
		result := compiler.Run(build.Settings{}, source.Program{Text: text})
		if result.IsOk() {
			fmt.Println(result.Value().UnwrapOr(tree.Program{}).Value)
			continue
		}
		fmt.Println(lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), "", func(d build.Diagnostic, all string) string { return all + d.Message }))
	}
}
`,
}

// A compiler works without Lean. Only transpiling requires modeled helpers.
func TestGenerateWithoutLean(t *testing.T) {
	f := newFixture(t)
	f.remove("lakefile.toml")
	f.remove("check/spec.go")
	for name, content := range unmodeled {
		f.write(name, content)
	}
	if out, err := f.run(false, "./..."); err != nil {
		t.Fatalf("got %s, %v", out, err)
	}
	f.expect(true)
	goCommand := func(args ...string) (string, error) {
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = f.root
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	want := "21\n\"nil\"\nstrconv.ParseUint: parsing \"x\": invalid syntax\n"
	if out, err := goCommand("run", "."); err != nil || out != want {
		t.Errorf("got %s, %v, want %s", out, err, want)
	}

	f.write("lakefile.toml", lakefile)
	f.replace("build/build.go", "func NewDiagnostic", "//golean:export\nfunc NewDiagnostic")
	if out, err := goCommand("tool", "go-lean", "transpile", "./checked"); err == nil || !strings.Contains(out, "helpers.Check") {
		t.Errorf("got %s, %v, want an error for the helper", out, err)
	}
}

func TestGenerateIncludesDependencies(t *testing.T) {
	f := newFixture(t)
	if out, err := f.run(false, "./check"); err != nil || strings.Contains(out, "mode/") || !strings.Contains(out, "Created tree/ir_gen.go") {
		t.Fatalf("got %s, %v", out, err)
	}
}

// The types of the project are the same if they come from a package of another
// module that imports the project, as in go-lean and Gosetta.
func TestGenerateWithCyclicModules(t *testing.T) {
	f := newFixture(t)
	f.write("other/go.mod", "module example.test/other\n\ngo 1.27.1\n")
	f.write("other/other.go", `package other

import "example.test/compiler/build"

type Diagnostic = build.Diagnostic
`)
	f.write("go.mod", f.files()["go.mod"]+"\nrequire example.test/other v0.0.0\nreplace example.test/other => ./other\n")
	f.replace("tree/spec.go", "build.Types()", "gosetta.NewCompilerTypes[build.Settings, other.Diagnostic, build.Span](build.NewDiagnostic)")
	f.replace("tree/spec.go", "import (", "import (\n\t\"example.test/other\"")
	if out, err := f.run(false, "./check"); err != nil {
		t.Fatalf("got %s, %v", out, err)
	}
}

func TestGenerateFailures(t *testing.T) {
	f := newFixture(t)
	f.expect(false, "Created check/pass_gen.go", "Created mode/lean.gen.go", "Created tree/ir_gen.go")
	restore := func(names ...string) {
		for _, name := range names {
			f.write(name, project[name])
		}
	}

	// The old output still has the type that the check refers to.
	f.replace("tree/spec.go", `"Program"`, `"Module"`)
	f.fails("check/model/check.go:9:17: undefined: tree.Program")
	restore("tree/spec.go")

	// The tree would change, but the later stage fails.
	f.replace("tree/spec.go", `"Value"`, `"Number"`)
	f.replace("check/spec.go", "	f := ", "	for range 2 {\n	}\n	f := ")
	f.fails(`check/spec.go:12:2: specs are read, not run: "for" is not supported`)
	restore("tree/spec.go", "check/spec.go")

	f.replace("check/spec.go", "f.Pass(f.Check(checkmodel.Check))", "f.Pass()")
	f.replace("tree/spec.go", "f.Record(root, ", "f.Record(root, f.Span(), f.Span(), ")
	f.fails("tree/spec.go:10:1: ")
	restore("tree/spec.go", "check/spec.go")

	f.replace("tree/spec.go", `"example.test/compiler/build"`, `"example.test/compiler/build"; _ "example.test/compiler/check"`)
	f.fails("import cycle")
	restore("tree/spec.go")

	f.write("tree/ir_gen.go", "package tree\n")
	f.fails("tree/ir_gen.go would overwrite a file not owned by gosetta")
	f.remove("tree/ir_gen.go")
	f.expect(false, "Created tree/ir_gen.go")

	if _, err := f.run(false, "./missing"); err == nil {
		t.Error("expected an error for a missing package")
	}
	if _, err := f.run(false, "fmt"); err == nil || !strings.Contains(err.Error(), "not in module") {
		t.Errorf("got %v for a package of another module", err)
	}
}
