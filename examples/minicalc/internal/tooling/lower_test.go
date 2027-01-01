package tooling

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/specload/spectest"
)

func TestLowering(t *testing.T) {
	sources := spectest.Run(t, "testdata/lowering", "testdata/desugar/mapping")

	// The rule order has no effect, and a sort that is never lowered needs no rule.
	if sources["RuleOrder"] == "" || sources["RuleOrder"] != sources["OtherRuleOrder"] {
		t.Error("rule registration order changed generated code")
	}

	nested := sources["NestedBuildAndCall"]
	call := strings.Index(nested, "LiteralWithDependencies(context, Input0, Input1, node.Text)")
	inner, outer := strings.Index(nested, ".MakeValue("), strings.Index(nested, ".MakeNot(")
	if call < 0 || inner <= call || outer <= inner {
		t.Error(nested)
	}

	source := sources["Desugaring"]
	first := strings.Index(source, "lowerExpr(node.Condition, context)")
	second := strings.Index(source, "lowerExpr(node.Body, step")
	if first < 0 || second <= first || !strings.Contains(source, "MakeUnless(") || !strings.Contains(source, "lowerExpr(node.Inner, step") {
		t.Fatal(source)
	}
	testMapping(t, source, ".")
	// This one only has to compile.
	testMapping(t, sources["HelperResults"], "^$")
}

// testMapping compiles the mapping package with a generated lowering and runs its tests that match a pattern.
func testMapping(t *testing.T, source, pattern string) {
	t.Helper()
	dir := t.TempDir()
	emitted := filepath.Join(dir, "pass_gen.go")
	if err := os.WriteFile(emitted, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	overlayTarget, err := filepath.Abs("testdata/desugar/mapping/pass_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	overlay, err := json.Marshal(struct{ Replace map[string]string }{map[string]string{overlayTarget: emitted}})
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(config, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-run", pattern, "-overlay", config, "./testdata/desugar/mapping")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated mapping failed: %v\n%s", err, output)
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
