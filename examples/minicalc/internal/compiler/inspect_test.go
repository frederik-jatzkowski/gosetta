package compiler_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/compiler"
	compilerinspect "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/compiler/inspect"
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
)

func TestInspectedPipeline(t *testing.T) {
	for _, source := range []string{
		"1",
		"let x: int = 10; let y: int = x + 20; y * 2",
		"let x: int = 10; let unused: int = 3; x",
		"let x: int = x; x",
		"let x: int = 1; let x: int = 2; x",
		"let x: bool = 1; x",
		"let x int = 1; x",
		"99999999999999999999",
		"$",
		"",
	} {
		for level := range uint(3) {
			settings := build.DefaultSettings()
			settings.OptimizationLevel = level
			input := lean.ByteArrayFromBytes([]byte(source))
			want := compiler.Run(settings, input)
			var events []inspect.Event
			got := compilerinspect.Run(settings, input, func(event inspect.Event) { events = append(events, event) })
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%q at level %d: got %v, want %v", source, level, got, want)
			}
			if !reflect.DeepEqual(compilerinspect.Run(settings, input, nil), want) {
				t.Errorf("%q at level %d: different result without an observer", source, level)
			}
			skipped := slices.ContainsFunc(events, func(event inspect.Event) bool { return event.Kind == inspect.Skipped })
			if want.IsOk() && skipped == settings.ShouldEliminateDeadCode() {
				t.Errorf("%q at level %d: skipped = %v", source, level, skipped)
			}
			if last := events[len(events)-1].Kind; last == inspect.Finished != want.IsOk() {
				t.Errorf("%q at level %d: last event is %v", source, level, last)
			}
		}
	}
}
