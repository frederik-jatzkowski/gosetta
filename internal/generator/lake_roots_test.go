package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func updatePassRoots(t *testing.T, root string, generated ...string) {
	t.Helper()
	_, after, err := PassRoots(root, generated, func(file string) (bool, error) {
		_, err := os.Stat(filepath.Join(root, file))
		return err == nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "lakefile.toml"), after, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLakeRootsKeepExistingModules(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "lakefile.toml")
	initial := "[[lean_lib]]\nname = \"Main\"\nsrcDir = \".\"\nroots = [\n  'Handwritten',\n  # BEGIN go-lean managed roots\n  # END go-lean managed roots\n]\n"
	if err := os.WriteFile(filename, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, module := range []string{"First", "Second"} {
		if err := os.WriteFile(filepath.Join(root, module+".lean"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		updatePassRoots(t, root, module+".lean")
	}
	count := func(module string, want int) {
		t.Helper()
		contents, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(contents), "'"+module+"'"); got != want {
			t.Fatalf("got %d roots for %s, want %d in:\n%s", got, module, want, contents)
		}
	}
	for _, module := range []string{"First", "Second", "Handwritten"} {
		count(module, 1)
	}
	if err := os.Remove(filepath.Join(root, "First.lean")); err != nil {
		t.Fatal(err)
	}
	updatePassRoots(t, root)
	count("First", 0)
	count("Second", 1)
}

func TestLakeRootsUseMostSpecificLibrary(t *testing.T) {
	root := t.TempDir()
	initial := `[[lean_lib]]
name = "Examples"
srcDir = "examples"
roots = [
  'ManualExample',
  # BEGIN go-lean managed roots
  'GoLeanExample',
  # END go-lean managed roots
]
[[lean_lib]]
name = "Core"
srcDir = "."
roots = [
  'ManualCore',
  # BEGIN go-lean managed roots
  'GoLeanCore',
  # END go-lean managed roots
]
`
	filename := filepath.Join(root, "lakefile.toml")
	if err := os.WriteFile(filename, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"examples/frontend/pass_gen.lean", "compiler/pass_gen.lean"} {
		path := filepath.Join(root, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatal(err)
		}
		updatePassRoots(t, root, filepath.FromSlash(file))
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	libraries := strings.Split(string(contents), "[[lean_lib]]")
	if !strings.Contains(libraries[1], "'frontend.pass_gen'") || strings.Contains(libraries[1], "'compiler.pass_gen'") || !strings.Contains(libraries[2], "'compiler.pass_gen'") || strings.Contains(libraries[2], "'frontend.pass_gen'") {
		t.Fatal(string(contents))
	}
	reversed := "[[lean_lib]]" + libraries[2] + "[[lean_lib]]" + libraries[1]
	if err := os.WriteFile(filename, []byte(reversed), 0644); err != nil {
		t.Fatal(err)
	}
	updatePassRoots(t, root, filepath.Join("examples", "frontend", "pass_gen.lean"))
	contents, err = os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != reversed {
		t.Fatalf("root placement depends on library order:\n%s", contents)
	}
	for _, entry := range []string{"'ManualExample'", "'GoLeanExample'", "'ManualCore'", "'GoLeanCore'"} {
		if strings.Count(string(contents), entry) != 1 {
			t.Fatalf("lost or duplicated %s", entry)
		}
	}
	layout, err := readLakeLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	model := leanPassModel{module: "example.test/compiler", layout: layout}
	if got := model.moduleName("example.test/compiler/examples/frontend/model", "frontendmodel"); got != "«frontend».«model».«frontendmodel»" {
		t.Fatalf("module = %s", got)
	}
	if got := leanCompilerModule("example.test/compiler", "example.test/compiler/examples/build", "build", layout); got != "«build».«build»" {
		t.Fatalf("diagnostics module = %s", got)
	}
}

func TestLakeRootsRejectDuplicateSourceDirectories(t *testing.T) {
	root := t.TempDir()
	library := `[[lean_lib]]
name = "%s"
srcDir = "shared"
roots = [
  # BEGIN go-lean managed roots
  # END go-lean managed roots
]
`
	config := fmt.Sprintf(library, "First") + fmt.Sprintf(library, "Second")
	if err := os.WriteFile(filepath.Join(root, "lakefile.toml"), []byte(config), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readLakeLayout(root); err == nil || !strings.Contains(err.Error(), "same srcDir") {
		t.Fatalf("expected ambiguous source directory error, got %v", err)
	}
}
