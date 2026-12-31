//go:build gosetta

package gosetta

// PipelineSpec is a sequence of executable passes and nested pipelines.
type PipelineSpec[S, D any] struct{}

// AnalysisPipelineSpec runs its steps on the current value and publishes
// their results without replacing the enclosing pipeline's current value.
type AnalysisPipelineSpec[S, D any] struct{}

// OptionalPipelineSpec conditionally runs its steps and returns the input tree type.
type OptionalPipelineSpec[S, D any] struct{}

// FixedPointPipelineSpec repeats its steps and returns the input tree type.
type FixedPointPipelineSpec[S, D any] struct{}

func (*PipelineSpec[S, D]) pipelineStep()           {}
func (*AnalysisPipelineSpec[S, D]) pipelineStep()   {}
func (*OptionalPipelineSpec[S, D]) pipelineStep()   {}
func (*FixedPointPipelineSpec[S, D]) pipelineStep() {}

type pipelineFactory[S, D any] struct{}
type analysisPipelineFactory[S, D any] struct{}
type optionalPipelineFactory[S, D any] struct{}
type fixedPointPipelineFactory[S, D any] struct{}

// PipelineFactory constructs pipelines sharing the compiler's settings type.
func (PipelineFactories) PipelineFactory[S, D, L any](compiler CompilerTypes[S, D, L]) pipelineFactory[S, D] {
	panic(notRun)
}

// AnalysisFactory constructs independently generated analysis pipelines.
func (PipelineFactories) AnalysisFactory[S, D, L any](compiler CompilerTypes[S, D, L]) analysisPipelineFactory[S, D] {
	panic(notRun)
}

// OptionalFactory constructs independently generated conditional pipelines.
func (PipelineFactories) OptionalFactory[S, D, L any](compiler CompilerTypes[S, D, L]) optionalPipelineFactory[S, D] {
	panic(notRun)
}

// FixedPointFactory constructs independently generated iterative pipelines.
func (PipelineFactories) FixedPointFactory[S, D, L any](compiler CompilerTypes[S, D, L]) fixedPointPipelineFactory[S, D] {
	panic(notRun)
}

func (pipelineFactory[S, D]) Pipeline(steps ...pipelineStep) *PipelineSpec[S, D] { panic(notRun) }

// Analysis defines an analysis pipeline owned by the calling package.
func (analysisPipelineFactory[S, D]) Analysis(steps ...pipelineStep) *AnalysisPipelineSpec[S, D] {
	panic(notRun)
}

// Optional defines a conditional pipeline owned by the calling package.
func (optionalPipelineFactory[S, D]) Optional(input treeSpec, enabled func(S) bool, steps ...pipelineStep) *OptionalPipelineSpec[S, D] {
	panic(notRun)
}

// FixedPoint repeats steps until no rewrite is reported or the settings limit is reached.
func (fixedPointPipelineFactory[S, D]) FixedPoint(input treeSpec, maxIterations func(S) uint, steps ...pipelineStep) *FixedPointPipelineSpec[S, D] {
	panic(notRun)
}
