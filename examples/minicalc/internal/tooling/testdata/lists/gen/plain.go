//go:build ignore

// Generates the passes without a separate Lean model, so go-lean has to prove
// that the generated walkers over recursive sorts terminate.
// Definitions are missing, since go-lean does not model their string messages.
package main

import (
	"go/format"
	"log"
	"os"
	"path/filepath"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/check"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/firstcheck"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/lowered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/plain/marked/tree"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
)

const lists = "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/"

func main() {
	dependencies := map[string]specgen.StageLocation{}
	for _, dep := range []struct{ path, name string }{
		{"syntax", "syntax"}, {"ir", "ir"}, {"resolved", "resolved"}, {"numbered", "numbered"}, {"bindings", "bindings"},
	} {
		dependencies[lists+dep.path] = specgen.StageLocation{Package: dep.name, ImportPath: lists + dep.path}
	}
	for name, spec := range map[string]any{
		"check":      check.Spec(),
		"firstcheck": firstcheck.Spec(),
		"lowered":    lowered.Spec(),
		"marked":     markedtree.Spec(),
	} {
		files, err := specgen.Render(spec, specgen.Context{
			StageLocation: specgen.StageLocation{Package: name, ImportPath: lists + "plain/" + name},
			Dependencies:  dependencies,
		})
		if err != nil {
			log.Fatalf("%s: %v", name, err)
		}
		dir := filepath.Join("examples/minicalc/internal/tooling/testdata/lists/plain", name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatal(err)
		}
		for _, file := range files {
			source, err := format.Source([]byte(file.Source))
			if err != nil {
				log.Fatalf("%s: %v", name, err)
			}
			if err := os.WriteFile(filepath.Join(dir, file.Filename), source, 0644); err != nil {
				log.Fatal(err)
			}
		}
	}
}
