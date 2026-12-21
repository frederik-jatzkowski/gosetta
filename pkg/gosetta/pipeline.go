//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
)

type pipelineStep interface{ pipelineStep() }

type pipelineFactory[S, D any] struct{ compiler compilerBinding }
type analysisPipelineFactory[S, D any] struct{ compiler compilerBinding }
type optionalPipelineFactory[S, D any] struct{ compiler compilerBinding }

// OptionalFactory constructs independently generated conditional pipelines.
func (PipelineFactories) OptionalFactory[S, D, L any](compiler CompilerTypes[S, D, L]) optionalPipelineFactory[S, D] {
	return optionalPipelineFactory[S, D]{compiler: compiler}
}

// OptionalPipelineSpec conditionally runs its steps and returns the input tree type.
type OptionalPipelineSpec[S, D any] struct {
	specSource
	options optionalPipeline
	steps   []pipelineStep
}

// Optional defines a conditional pipeline owned by the calling package.
func (f optionalPipelineFactory[S, D]) Optional(input treeSpec, enabled func(S) bool, steps ...pipelineStep) *OptionalPipelineSpec[S, D] {
	return &OptionalPipelineSpec[S, D]{
		specSource: captureSpecSource().withCompiler(f.compiler),
		options:    optionalPipeline{input: input, enabled: enabled},
		steps:      append([]pipelineStep(nil), steps...),
	}
}

func (*OptionalPipelineSpec[S, D]) pipelineStep()                       {}
func (*OptionalPipelineSpec[S, D]) isAnalysis() bool                    { return false }
func (p *OptionalPipelineSpec[S, D]) optionalDetails() optionalPipeline { return p.options }
func (p *OptionalPipelineSpec[S, D]) pipelineDetails() (reflect.Type, []pipelineStep) {
	return reflect.TypeFor[S](), p.steps
}

// Generate writes the Go and Lean drivers for this optional pipeline.
func (p *OptionalPipelineSpec[S, D]) Generate() error { return generateOwned(p) }

func (p *OptionalPipelineSpec[S, D]) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("optional pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *OptionalPipelineSpec[S, D]) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}

// PipelineFactory constructs pipelines sharing the compiler's settings type.
func (PipelineFactories) PipelineFactory[S, D, L any](compiler CompilerTypes[S, D, L]) pipelineFactory[S, D] {
	return pipelineFactory[S, D]{compiler: compiler}
}

// AnalysisFactory constructs independently generated analysis pipelines.
func (PipelineFactories) AnalysisFactory[S, D, L any](compiler CompilerTypes[S, D, L]) analysisPipelineFactory[S, D] {
	return analysisPipelineFactory[S, D]{compiler: compiler}
}

// PipelineSpec is a sequence of executable passes and nested pipelines.
type PipelineSpec[S, D any] struct {
	specSource
	steps []pipelineStep
}

// AnalysisPipelineSpec runs its steps on the current value and publishes
// their results without replacing the enclosing pipeline's current value.
type AnalysisPipelineSpec[S, D any] struct {
	specSource
	steps []pipelineStep
}

func (f pipelineFactory[S, D]) Pipeline(steps ...pipelineStep) *PipelineSpec[S, D] {
	return &PipelineSpec[S, D]{specSource: captureSpecSource().withCompiler(f.compiler), steps: append([]pipelineStep(nil), steps...)}
}

// Analysis defines an analysis pipeline owned by the calling package.
func (f analysisPipelineFactory[S, D]) Analysis(steps ...pipelineStep) *AnalysisPipelineSpec[S, D] {
	return &AnalysisPipelineSpec[S, D]{specSource: captureSpecSource().withCompiler(f.compiler), steps: append([]pipelineStep(nil), steps...)}
}

func (*PipelineSpec[S, D]) pipelineStep()         {}
func (*AnalysisPipelineSpec[S, D]) pipelineStep() {}
func (*ParserSpec) pipelineStep()                 {}
func (*AttrSpec) pipelineStep()                   {}
func (*DefSpec) pipelineStep()                    {}
func (*ValidationSpec) pipelineStep()             {}
func (*LowerSpec) pipelineStep()                  {}
func (*TransformSpec) pipelineStep()              {}
func (*GraphProjectionSpec) pipelineStep()        {}
func (*GraphAnalysisSpec) pipelineStep()          {}

type pipelineDescription interface {
	pipelineDetails() (reflect.Type, []pipelineStep)
	isAnalysis() bool
}

func (*PipelineSpec[S, D]) isAnalysis() bool         { return false }
func (*AnalysisPipelineSpec[S, D]) isAnalysis() bool { return true }

func (p *PipelineSpec[S, D]) pipelineDetails() (reflect.Type, []pipelineStep) {
	return reflect.TypeFor[S](), p.steps
}

func (p *AnalysisPipelineSpec[S, D]) pipelineDetails() (reflect.Type, []pipelineStep) {
	return reflect.TypeFor[S](), p.steps
}

// Generate writes the Go and Lean drivers for this pipeline.
func (p *PipelineSpec[S, D]) Generate() error { return generateOwned(p) }

func (p *PipelineSpec[S, D]) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *PipelineSpec[S, D]) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}

// Generate writes the Go and Lean drivers for this analysis pipeline.
func (p *AnalysisPipelineSpec[S, D]) Generate() error { return generateOwned(p) }

func (p *AnalysisPipelineSpec[S, D]) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("analysis pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *AnalysisPipelineSpec[S, D]) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}
