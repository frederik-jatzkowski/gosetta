//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
)

type fixedPointPipelineFactory[S, D any] struct{ compiler compilerBinding }

// FixedPointFactory constructs independently generated iterative pipelines.
func (PipelineFactories) FixedPointFactory[S, D, L any](compiler CompilerTypes[S, D, L]) fixedPointPipelineFactory[S, D] {
	return fixedPointPipelineFactory[S, D]{compiler: compiler}
}

// FixedPointPipelineSpec repeats its steps and returns the input tree type.
type FixedPointPipelineSpec[S, D any] struct {
	specSource
	options fixedPointPipeline
	steps   []pipelineStep
}

// FixedPoint repeats steps until no rewrite is reported or the settings limit is reached.
func (f fixedPointPipelineFactory[S, D]) FixedPoint(input treeSpec, maxIterations func(S) uint, steps ...pipelineStep) *FixedPointPipelineSpec[S, D] {
	return &FixedPointPipelineSpec[S, D]{
		specSource: captureSpecSource().withCompiler(f.compiler),
		options:    fixedPointPipeline{input: input, maxIterations: maxIterations},
		steps:      append([]pipelineStep(nil), steps...),
	}
}

func (*FixedPointPipelineSpec[S, D]) pipelineStep()    {}
func (*FixedPointPipelineSpec[S, D]) isAnalysis() bool { return false }
func (p *FixedPointPipelineSpec[S, D]) fixedPointDetails() fixedPointPipeline {
	return p.options
}
func (p *FixedPointPipelineSpec[S, D]) pipelineDetails() (reflect.Type, []pipelineStep) {
	return reflect.TypeFor[S](), p.steps
}

// Generate writes the Go and Lean drivers for this fixed-point pipeline.
func (p *FixedPointPipelineSpec[S, D]) Generate() error { return generateOwned(p) }

func (p *FixedPointPipelineSpec[S, D]) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("fixed-point pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *FixedPointPipelineSpec[S, D]) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	return buildPipeline(p, model)
}

type fixedPointPipelineDescription interface {
	fixedPointDetails() fixedPointPipeline
}

type fixedPointPipeline struct {
	input         treeSpec
	maxIterations any
}

// fixedPointRewrites checks tree-changing steps on the primary flow, including
// those hidden behind independently generated child pipelines.
func fixedPointRewrites(steps []pipelineStep) (bool, error) {
	rewrites := false
	for _, step := range steps {
		switch step := step.(type) {
		case *TransformSpec:
			rewrites = true
		case attributePass, *ValidationSpec:
			// These preserve the tree or add attributes.
		case pipelineDescription:
			if step.isAnalysis() {
				continue
			}
			_, children := step.pipelineDetails()
			changes, err := fixedPointRewrites(children)
			if err != nil {
				return false, err
			}
			rewrites = rewrites || changes
		default:
			return false, fmt.Errorf("fixed-point pipeline cannot use %T on its primary tree flow", step)
		}
	}
	return rewrites, nil
}
