package main

import (
	"fmt"
	"io/fs"
	"os"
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
		fmt.Sprintf("\nrequire github.com/frederik-jatzkowski/gosetta v0.0.0\nreplace github.com/frederik-jatzkowski/gosetta => %q\n", filepath.ToSlash(repo)))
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
	generated := []string{"check/pass_gen.go", "check/pass_gen.lean", "mode/lean.gen.go", "tree/ir_gen.go"}
	prefixed := func(action string) []string {
		var lines []string
		for _, name := range generated {
			lines = append(lines, action+" "+name)
		}
		return lines
	}
	f.expect(true, append(prefixed("Missing"), "Outdated lakefile.toml")...)
	f.expect(false, append(prefixed("Created"), "Updated lakefile.toml")...)
	f.expect(true)
	f.expect(false)
	if !strings.Contains(f.files()["lakefile.toml"], "'check.pass_gen'") {
		t.Error("the pass model is not a Lake root")
	}

	f.replace("tree/ir_gen.go", "Value uint", "Value int")
	f.expect(true, "Outdated tree/ir_gen.go")
	f.expect(false, "Updated tree/ir_gen.go")

	// The other files of the packages stay.
	f.remove("check/spec.go")
	f.write("mode/mode.go", "package mode\n")
	f.expect(true, "Left over check/pass_gen.go", "Left over check/pass_gen.lean", "Left over mode/lean.gen.go", "Outdated lakefile.toml")
	f.expect(false, "Deleted check/pass_gen.go", "Deleted check/pass_gen.lean", "Deleted mode/lean.gen.go", "Updated lakefile.toml")
	f.expect(true)
	files := f.files()
	if files["check/model/check.go"] != project["check/model/check.go"] || strings.Contains(files["lakefile.toml"], "pass_gen") {
		t.Error("cleanup removed too much or too little")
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
	f.expect(false, "Created check/pass_gen.go", "Created check/pass_gen.lean", "Created mode/lean.gen.go", "Created tree/ir_gen.go", "Updated lakefile.toml")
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
