package generator

import (
	"go/types"
	"strings"
	"testing"
)

func TestFixedPointSettingsLimit(t *testing.T) {
	packages := newTestPackages(t)
	settings := packages.typ(testSettings, "Settings")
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
			callback:  settingsCallable{pkg: settings.PkgPath(), function: "Limit"},
			iterative: true,
		},
	}
	ctx := stageContext{StageLocation: stageLocation{Package: "fixture"}}
	ctx.Compiler.Diagnostic = packages.typ(testSettings, "Diagnostic")
	source := renderPipeline(ctx, settings, resolver, output)[0].Source
	if strings.Count(source, "Limit(settings)") != 1 ||
		!strings.Contains(source, "lean.FoldNUntil(") ||
		!strings.Contains(source, "Stop: !round.Changed") {
		t.Fatalf("expected one limit evaluation and early exit in the round loop:\n%s", source)
	}
}

// Go rejects unused variables, but the stage can still fail.
func TestUnusedResultKeepsFailure(t *testing.T) {
	packages := newTestPackages(t)
	input := pipelineValue{typ: types.Typ[types.Int], goRef: "input"}
	stage := specLocation{StageLocation: stageLocation{ImportPath: "fixture.test/check"}}
	resolver := &pipelineResolver{input: input, calls: []pipelineCall{{
		owner: stage, entry: "Run", fallible: true, inputs: []pipelineValue{input}, primary: pipelineValue{goRef: "value0"},
	}}}
	ctx := stageContext{StageLocation: stageLocation{Package: "fixture"}}
	ctx.Compiler.Diagnostic = packages.typ(testSettings, "Diagnostic")
	source := renderPipeline(ctx, packages.typ(testSettings, "Settings"), resolver, input)[0].Source
	if strings.Contains(source, "value0") || !strings.Contains(source, "if result0.IsErr()") ||
		!strings.Contains(source, "Step{Value: input, Changed: false}") {
		t.Fatalf("unexpected driver:\n%s", source)
	}
}

func TestFixedPointRequiresPrimaryFlowRewrites(t *testing.T) {
	analysis := &AnalysisPipelineSpec{steps: []pipelineStep{&TransformSpec{}}}
	if rewrites, err := fixedPointRewrites([]pipelineStep{analysis, &ValidationSpec{}}); rewrites || err != nil {
		t.Fatalf("analysis reported a primary rewrite: %t, %v", rewrites, err)
	}
	ordinary := &PipelineSpec{steps: []pipelineStep{&TransformSpec{}}}
	if rewrites, err := fixedPointRewrites([]pipelineStep{ordinary}); !rewrites || err != nil {
		t.Fatalf("nested rewrite was missed: %t, %v", rewrites, err)
	}
	ordinary.steps = append(ordinary.steps, &LowerSpec{})
	if _, err := fixedPointRewrites([]pipelineStep{ordinary}); err == nil {
		t.Fatal("accepted lowering on the primary tree flow of a nested pipeline")
	}
}
