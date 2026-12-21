//go:build gosetta

package gosetta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConcurrentLakeRootUpdatesKeepBothModules(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "lakefile.toml")
	initial := "roots = [\n  'Handwritten',\n  # BEGIN go-lean managed roots\n  # END go-lean managed roots\n]\n"
	if err := os.WriteFile(filename, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}
	modules := []string{"First", "Second"}
	for _, module := range modules {
		if err := os.WriteFile(filepath.Join(root, module+".lean"), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	results := make(chan error, len(modules))
	start := make(chan struct{})
	for _, module := range modules {
		go func() {
			<-start
			results <- updatePassRoots(root, []string{module})
		}()
	}
	close(start)
	for range modules {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	for _, module := range append(modules, "Handwritten") {
		if strings.Count(string(contents), "'"+module+"'") != 1 {
			t.Fatalf("expected one %s root in:\n%s", module, contents)
		}
	}
}
