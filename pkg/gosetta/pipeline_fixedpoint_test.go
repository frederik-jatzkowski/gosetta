//go:build gosetta

package gosetta

import (
	"go/types"
	"reflect"
	"strings"
	"testing"
)

//golean:export
func FixedPointTestLimit(optionalTestSettings) uint { return 5 }

func TestFixedPointSettingsLimit(t *testing.T) {
	settings := reflect.TypeFor[optionalTestSettings]()
	uintType := reflect.TypeFor[uint]()
	if _, err := resolveSettingsCallable(FixedPointTestLimit, settings, uintType, "fixed-point limit"); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []any{nil, optionalTestSettings.Enabled, func(optionalTestSettings) uint { return 1 }} {
		if _, err := resolveSettingsCallable(invalid, settings, uintType, "fixed-point limit"); err == nil {
			t.Errorf("accepted invalid limit %T", invalid)
		}
	}

	intType := types.Typ[types.Int]
	input := pipelineValue{typ: intType, goRef: "input"}
	output := pipelineValue{typ: intType, goRef: "value0"}
	resolver := &pipelineResolver{
		input: input,
		calls: []pipelineCall{{
			owner:     specLocation{StageLocation: stageLocation{ImportPath: "fixture.test/rewrite"}},
			entry:     "Run",
			transform: true,
			inputs:    []pipelineValue{input},
			primary:   output,
			output:    intType,
		}},
		treeDriver: &treePipelineDriver{
			callback:  settingsCallable{pkg: settings.PkgPath(), function: "FixedPointTestLimit"},
			iterative: true,
		},
	}
	ctx := stageContext{StageLocation: stageLocation{Package: "fixture"}}
	ctx.Compiler.Diagnostic = reflect.TypeFor[AnalysisTestDiagnostic]()
	source := renderGoPipeline(ctx, settings, resolver, output)[0].Source
	if strings.Count(source, "FixedPointTestLimit(settings)") != 1 ||
		!strings.Contains(source, "for remaining :=") ||
		!strings.Contains(source, "if !round.Changed { break }") {
		t.Fatalf("expected one limit evaluation and early exit in the round loop:\n%s", source)
	}
}

func TestFixedPointRequiresPrimaryFlowRewrites(t *testing.T) {
	analysis := &AnalysisPipelineSpec[optionalTestSettings, AnalysisTestDiagnostic]{steps: []pipelineStep{&TransformSpec{}}}
	if rewrites, err := fixedPointRewrites([]pipelineStep{analysis, &ValidationSpec{}}); rewrites || err != nil {
		t.Fatalf("analysis reported a primary rewrite: %t, %v", rewrites, err)
	}
	ordinary := &PipelineSpec[optionalTestSettings, AnalysisTestDiagnostic]{steps: []pipelineStep{&TransformSpec{}}}
	if rewrites, err := fixedPointRewrites([]pipelineStep{ordinary}); !rewrites || err != nil {
		t.Fatalf("nested rewrite was missed: %t, %v", rewrites, err)
	}
	ordinary.steps = append(ordinary.steps, &LowerSpec{})
	if _, err := fixedPointRewrites([]pipelineStep{ordinary}); err == nil {
		t.Fatal("accepted lowering on the primary tree flow of a nested pipeline")
	}
}
