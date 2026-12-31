package stateful_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/loop"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/maybe"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser"
)

func value[T any](t *testing.T, result lean.Result[T, build.Diagnostics]) T {
	t.Helper()
	if !result.IsOk() {
		t.Fatal(failure(result))
	}
	var zero T
	return result.Value().UnwrapOr(zero)
}

func failure[T any](result lean.Result[T, build.Diagnostics]) string {
	var all []string
	lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), 0, func(d build.Diagnostic, _ int) int {
		span := d.Span.UnwrapOr(build.SourceSpan{})
		all = append(all, fmt.Sprintf("%s@%d-%d", d.Message, span.Start, span.End))
		return 0
	})
	return strings.Join(all, ", ")
}

func resolve(t *testing.T, source string) resolvedmodel.Program {
	t.Helper()
	program := value(t, parser.Parse(lean.ByteArrayFromBytes([]byte(source))))
	return value(t, resolved.Run(program, value(t, bindings.Run(program))))
}

func runSlots(t *testing.T, source string) lean.Result[slotsmodel.Program, build.Diagnostics] {
	t.Helper()
	return slots.Run(value(t, numbered.Run(resolve(t, source))))
}

// fields returns the values of a field in traversal order. Attributes are the
// last fields of a node, so children come first.
func fields(tree any, name string) []string {
	var all []string
	var visit func(reflect.Value)
	visit = func(node reflect.Value) {
		switch node.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !node.IsNil() {
				visit(node.Elem())
			}
		case reflect.Struct:
			for field, member := range node.Fields() {
				if field.Name == name {
					all = append(all, fmt.Sprint(member))
				}
				visit(member)
			}
		}
	}
	visit(reflect.ValueOf(tree))
	return all
}

const everyForm = "type a = { x: int, y: { z: int } } type b = int " +
	"fn f(p: int, q: int) : int { let v = 7; let w; if v { mark m n; } else { print (1;7) ,| [7, 5]; }; if w { }; print [v]; } fn g() { }"

func TestIDs(t *testing.T) {
	program := value(t, identified.Run(value(t, runSlots(t, everyForm))))
	next := uint64(1)
	var visit func(reflect.Value)
	visit = func(node reflect.Value) {
		switch node.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !node.IsNil() {
				visit(node.Elem())
			}
		case reflect.Struct:
			for _, member := range node.Fields() {
				visit(member)
			}
			if node.Type().PkgPath() != reflect.TypeFor[identifiedmodel.Program]().PkgPath() || node.FieldByName("payload").IsValid() {
				return
			}
			id := node.FieldByName("ID")
			if !id.IsValid() {
				t.Errorf("%s has no ID", node.Type())
			} else if id.Uint() != next {
				t.Errorf("%s: got ID %d, want %d", node.Type(), id.Uint(), next)
			}
			next++
		}
	}
	visit(reflect.ValueOf(program))
	if next < 35 {
		t.Errorf("visited only %d nodes", next-1)
	}
	if again := value(t, identified.Run(value(t, runSlots(t, everyForm)))); !reflect.DeepEqual(again, program) {
		t.Error("a second run gives other IDs")
	}
}

func TestRecordState(t *testing.T) {
	// The last value of each function is the number of slots used so far.
	for _, test := range []struct{ name, source, want string }{
		{"equal numbers", "fn f() { print 7 ,| 5 ,| 7 ,| 6 ,| 5; }", "0 1 0 2 1 3"},
		{"across functions", "fn f() { print 7; } type a = int fn g() { let n; print n ,| 5 ,| 7; }", "0 1 1 0 2"},
		{"nested", "fn f() { let v = 7; if 5 { print (7;6); } else { print [5, 7]; }; }", "0 1 0 2 1 0 3"},
		{"empty lists and absent parts", "fn f() { } fn g() { let n; }", "0 0"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := strings.Join(fields(value(t, runSlots(t, test.source)), "Slot"), " "); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestFirstFailureStops(t *testing.T) {
	if got := failure(runSlots(t, "fn f() { print 1 ,| 2 ,| 3 ,| 1 ,| 4 ,| 5; }")); got != "too many numbers@35-36" {
		t.Errorf("got %q", got)
	}
}

func TestAbstractState(t *testing.T) {
	program := resolve(t, "fn f() { print 7 ,| 5; }")
	settings := build.Settings{OptimizationLevel: 2}
	if got := strings.Join(fields(value(t, maybe.Run(settings, program)), "Text"), " "); got != "71 52" {
		t.Errorf("optional pipeline: got %s", got)
	}
	// The limit is five rounds.
	if got := strings.Join(fields(value(t, loop.Run(settings, program)), "Text"), " "); got != "711111 522222" {
		t.Errorf("fixed-point pipeline: got %s", got)
	}
}

func TestLoweringUsesIDs(t *testing.T) {
	for level := range 3 {
		module := value(t, compiler.Run(build.Settings{OptimizationLevel: uint(level)}, lean.ByteArrayFromBytes([]byte("type a = int fn f() { print 7; }"))))
		var got []string
		lean.FoldList(module.Decls, 0, func(decl ir.Decl, _ int) int {
			alias := decl.Case().(ir.Alias)
			got = append(got, fmt.Sprintf("%s:%d", alias.Name, alias.Type.Case().(ir.Scalar).Size))
			return 0
		})
		if want := "a:2 f:5"; strings.Join(got, " ") != want {
			t.Errorf("level %d: got %s, want %s", level, got, want)
		}
	}
}
