//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
)

type pipelineStep interface{ pipelineStep() }

type pipelineFactory[S, D any] struct{ compiler compilerBinding }

// NewPipelineFactory constructs pipelines sharing the compiler's settings type.
func NewPipelineFactory[S, D, L any](compiler CompilerTypes[S, D, L]) pipelineFactory[S, D] {
	return pipelineFactory[S, D]{compiler: compiler}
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

func (f pipelineFactory[S, D]) Analysis(steps ...pipelineStep) *AnalysisPipelineSpec[S, D] {
	return &AnalysisPipelineSpec[S, D]{specSource: specSource{}.withCompiler(f.compiler), steps: append([]pipelineStep(nil), steps...)}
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
}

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
