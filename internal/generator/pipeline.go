package generator

import (
	"fmt"
)

type pipelineStep interface{ pipelineStep() }

type pipelineFactory struct{ compiler compilerBinding }
type analysisPipelineFactory struct{ compiler compilerBinding }
type optionalPipelineFactory struct{ compiler compilerBinding }

// OptionalFactory constructs independently generated conditional pipelines.
func (PipelineFactories) OptionalFactory(_, _, _ *Type, compiler CompilerTypes) optionalPipelineFactory {
	return optionalPipelineFactory{compiler: compiler}
}

// OptionalPipelineSpec conditionally runs its steps and returns the input tree type.
type OptionalPipelineSpec struct {
	specSource
	options optionalPipeline
	steps   []pipelineStep
}

// Optional defines a conditional pipeline owned by the calling package.
func (f optionalPipelineFactory) Optional(input treeSpec, enabled *Func, steps ...pipelineStep) *OptionalPipelineSpec {
	return &OptionalPipelineSpec{
		specSource: sourceOf(f.compiler),
		options:    optionalPipeline{input: input, enabled: enabled},
		steps:      append([]pipelineStep(nil), steps...),
	}
}

func (*OptionalPipelineSpec) pipelineStep()                       {}
func (*OptionalPipelineSpec) isAnalysis() bool                    { return false }
func (p *OptionalPipelineSpec) optionalDetails() optionalPipeline { return p.options }
func (p *OptionalPipelineSpec) pipelineDetails() (*Type, []pipelineStep) {
	return p.compiler.Settings, p.steps
}

func (p *OptionalPipelineSpec) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("optional pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *OptionalPipelineSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}

// PipelineFactory constructs pipelines sharing the compiler's settings type.
func (PipelineFactories) PipelineFactory(_, _, _ *Type, compiler CompilerTypes) pipelineFactory {
	return pipelineFactory{compiler: compiler}
}

// AnalysisFactory constructs independently generated analysis pipelines.
func (PipelineFactories) AnalysisFactory(_, _, _ *Type, compiler CompilerTypes) analysisPipelineFactory {
	return analysisPipelineFactory{compiler: compiler}
}

// PipelineSpec is a sequence of executable passes and nested pipelines.
type PipelineSpec struct {
	specSource
	steps []pipelineStep
}

// AnalysisPipelineSpec runs its steps on the current value and publishes
// their results without replacing the enclosing pipeline's current value.
type AnalysisPipelineSpec struct {
	specSource
	steps []pipelineStep
}

func (f pipelineFactory) Pipeline(steps ...pipelineStep) *PipelineSpec {
	return &PipelineSpec{specSource: sourceOf(f.compiler), steps: append([]pipelineStep(nil), steps...)}
}

// Analysis defines an analysis pipeline owned by the calling package.
func (f analysisPipelineFactory) Analysis(steps ...pipelineStep) *AnalysisPipelineSpec {
	return &AnalysisPipelineSpec{specSource: sourceOf(f.compiler), steps: append([]pipelineStep(nil), steps...)}
}

func (*PipelineSpec) pipelineStep()         {}
func (*AnalysisPipelineSpec) pipelineStep() {}
func (*ParserSpec) pipelineStep()           {}
func (*AttrSpec) pipelineStep()             {}
func (*DefSpec) pipelineStep()              {}
func (*ValidationSpec) pipelineStep()       {}
func (*LowerSpec) pipelineStep()            {}
func (*TransformSpec) pipelineStep()        {}
func (*GraphProjectionSpec) pipelineStep()  {}
func (*GraphAnalysisSpec) pipelineStep()    {}

type pipelineDescription interface {
	pipelineDetails() (*Type, []pipelineStep)
	isAnalysis() bool
}

func (*PipelineSpec) isAnalysis() bool         { return false }
func (*AnalysisPipelineSpec) isAnalysis() bool { return true }

func (p *PipelineSpec) pipelineDetails() (*Type, []pipelineStep) {
	return p.compiler.Settings, p.steps
}

func (p *AnalysisPipelineSpec) pipelineDetails() (*Type, []pipelineStep) {
	return p.compiler.Settings, p.steps
}

func (p *PipelineSpec) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *PipelineSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}

func (p *AnalysisPipelineSpec) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("analysis pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *AnalysisPipelineSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}
