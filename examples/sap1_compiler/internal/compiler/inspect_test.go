package compiler_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/compiler"
	compilerinspect "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/compiler/inspect"
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
)

func TestInspectedPipeline(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "*.sap"))
	if err != nil || len(files) == 0 {
		t.Fatalf("found %d programs, error %v", len(files), err)
	}
	sources := map[string][]byte{"syntax error": []byte("("), "unknown name": []byte("fn main() { missing = 1; }")}
	for _, file := range files {
		if sources[filepath.Base(file)], err = os.ReadFile(file); err != nil {
			t.Fatal(err)
		}
	}
	rounds := 0
	for name, source := range sources {
		for level := range uint(3) {
			settings := build.Settings{OptimizationLevel: level}
			input := lean.ByteArrayFromBytes(source)
			want := compiler.Run(settings, input)
			got := compilerinspect.Run(settings, input, func(event inspect.Event) {
				if event.Kind == inspect.Started && event.Stage.Kind == "round" {
					rounds++
				}
			})
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s at level %d: got %v, want %v", name, level, got, want)
			}
		}
	}
	if rounds < 2 {
		t.Errorf("only %d fixed-point rounds were reported", rounds)
	}
}
