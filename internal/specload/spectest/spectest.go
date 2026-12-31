// Package spectest tests specs that are ordinary source files.
package spectest

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/generator"
	"github.com/frederik-jatzkowski/gosetta/internal/specload"
)

// Run renders the spec of every function in the package at dir as a stage of the
// package at stage, or of its own package if stage is empty. Both are relative to
// the test. A comment such as
//
//	// want "duplicate rule"
//
// above a function expects an error with that text and a position in the package.
// Run returns the source of the first file of each valid spec by function name.
func Run(t *testing.T, dir, stage string) map[string]string {
	t.Helper()
	reader, err := specload.NewReader(".")
	if err != nil {
		t.Fatal(err)
	}
	importPath := func(dir string) string {
		t.Helper()
		root, module := reader.Module()
		absolute, err := filepath.Abs(dir)
		if err != nil {
			t.Fatal(err)
		}
		relative, err := filepath.Rel(root, absolute)
		if err != nil {
			t.Fatal(err)
		}
		return path.Join(module, filepath.ToSlash(relative))
	}
	if stage == "" {
		stage = dir
	}
	specs, location := importPath(dir), importPath(stage)
	functions, err := reader.Functions(specs)
	if err != nil {
		t.Fatal(err)
	}
	if len(functions) == 0 {
		t.Fatalf("no specs in %s", dir)
	}
	sources := map[string]string{}
	for _, fn := range functions {
		t.Run(fn.Name.Name, func(t *testing.T) {
			want := ""
			for line := range strings.Lines(fn.Doc.Text()) {
				if quoted, ok := strings.CutPrefix(strings.TrimSpace(line), "want "); ok {
					if want, err = strconv.Unquote(quoted); err != nil {
						t.Fatalf("invalid want comment %s", quoted)
					}
				}
			}
			files, err := reader.Render(specs, fn.Name.Name, generator.StageLocation{Package: path.Base(location), ImportPath: location})
			switch {
			case want == "" && err != nil:
				t.Fatal(err)
			case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
				t.Fatalf("got %v, want %q", err, want)
			case want != "" && !strings.HasPrefix(err.Error(), filepath.Dir(reader.Position(fn.Pos()).Filename)):
				t.Fatalf("%v has no position in the package of the spec", err)
			case len(files) != 0:
				sources[fn.Name.Name] = files[0].Source
			}
		})
	}
	return sources
}
