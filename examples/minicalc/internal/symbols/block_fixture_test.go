package symbols

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecursiveBlockFixture(t *testing.T) {
	repo := filepath.Join("..", "..", "..", "..")
	lean := strings.TrimSpace(fixtureGo(t, repo, "list", "-m", "-f", "{{.Dir}}", "github.com/frederik-jatzkowski/go-lean"))
	root := t.TempDir()
	for _, dir := range []string{"pkg", "internal", "examples/minicalc"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, dir)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join(repo, dir))); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum", "lean-toolchain", "lakefile.toml"} {
		fixtureCopy(t, filepath.Join(repo, name), filepath.Join(root, name))
	}
	for _, file := range []struct{ fixture, target string }{
		{"tokens.go", "internal/tokens/spec.go"},
		{"syntax.go", "internal/syntax/spec.go"},
		{"pass.go", "internal/symbols/pass.go"},
		{"blocks_test.go", "internal/symbols/blocks_test.go"},
		{"Termination.lean", "internal/symbols/Termination.lean"},
	} {
		fixtureCopy(t, filepath.Join("testdata", "block", file.fixture), filepath.Join(root, "examples", "minicalc", file.target))
	}
	fixtureGo(t, root, "work", "init", ".", lean)
	fixtureGo(t, root, "run", "-tags=gosetta,gosettagen", "./examples/minicalc/tools/gosettagen/tokens.go")
	fixtureGo(t, root, "run", "-tags=gosetta,gosettagen", "./examples/minicalc/tools/gosettagen/syntax.go")
	fixtureGo(t, root, "tool", "go-lean", "generate", "./examples/minicalc/internal/syntax")
	fixtureGo(t, root, "run", "-tags=gosetta,gosettagen", "./examples/minicalc/tools/gosettagen/parser.go")
	fixtureGo(t, root, "run", "-tags=gosetta,gosettagen", "./examples/minicalc/tools/gosettagen/symbols.go")
	fixtureGo(t, root, "test", "./examples/minicalc/internal/symbols", "-run", "^TestRecursiveBlocks")
	fixtureGo(t, root, "tool", "go-lean", "verify", "./examples/minicalc/internal/symbols/model")
}

func fixtureGo(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "go", args...)
	command.Dir = dir
	if filepath.IsAbs(dir) {
		workspace := filepath.Join(dir, "go.work")
		if args[0] == "work" {
			workspace = "off"
		}
		command.Env = append(os.Environ(), "GOWORK="+workspace)
	}
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go %v: %v\n%s", args, err, output)
	}
	return string(output)
}

func fixtureCopy(t *testing.T, source, destination string) {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, data, 0644); err != nil {
		t.Fatal(err)
	}
}
