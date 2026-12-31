package symbols

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
	"github.com/frederik-jatzkowski/gosetta/internal/specload"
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
	} {
		fixtureCopy(t, filepath.Join("testdata", "block", file.fixture), filepath.Join(root, "examples", "minicalc", file.target))
	}
	fixtureGo(t, root, "work", "init", ".", lean)
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	module, changes, err := specload.Plan(root, "./examples/minicalc/internal/syntax/parser", "./examples/minicalc/internal/symbols")
	if err != nil {
		t.Fatal(err)
	}
	if err := gowriter.Apply(module, changes); err != nil {
		t.Fatal(err)
	}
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
