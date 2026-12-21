//go:build gosetta

package gosetta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrerequisiteInterfaceRejectsStaleConsumer(t *testing.T) {
	const module = "example.test/compiler"
	root := t.TempDir()
	location := func(name string) specLocation {
		return specLocation{
			StageLocation: stageLocation{Package: name, ImportPath: module + "/" + name, OutputDir: filepath.Join(root, name)},
			root:          root,
			module:        module,
		}
	}
	producer, consumer, parent := location("producer"), location("consumer"), location("parent")
	write := func(location specLocation, types string, dependencies map[string]string) {
		t.Helper()
		if err := os.MkdirAll(location.OutputDir, 0755); err != nil {
			t.Fatal(err)
		}
		metadata, err := interfaceSource(location, []SourceFile{{
			Filename: "pass_gen.go",
			Source:   "package " + location.Package + "\n" + types + "\n",
		}}, dependencies)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(location.OutputDir, metadata.Filename), []byte(metadata.Source), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(producer, "type Output int", nil)
	dependencies, err := prerequisiteInterfaces(consumer, map[string]stageLocation{"producer": producer.StageLocation})
	if err != nil {
		t.Fatal(err)
	}
	write(consumer, "type Result int", dependencies)
	direct := map[string]stageLocation{"consumer": consumer.StageLocation}
	if _, err := prerequisiteInterfaces(parent, direct); err != nil {
		t.Fatal(err)
	}
	write(producer, "type Output string", nil)
	if _, err := prerequisiteInterfaces(parent, direct); err == nil || !strings.Contains(err.Error(), "stale interface for "+consumer.ImportPath) {
		t.Fatalf("got %v, want a stale consumer diagnostic", err)
	}
}
