package generator

import (
	"fmt"
)

type fixedPointPipelineFactory struct{ compiler compilerBinding }

// FixedPointFactory constructs independently generated iterative pipelines.
func (PipelineFactories) FixedPointFactory(_, _, _ *Type, compiler CompilerTypes) fixedPointPipelineFactory {
	return fixedPointPipelineFactory{compiler: compiler}
}

// FixedPointPipelineSpec repeats its steps and returns the input tree type.
type FixedPointPipelineSpec struct {
	specSource
	options fixedPointPipeline
	steps   []pipelineStep
}

// FixedPoint repeats steps until no rewrite is reported or the settings limit is reached.
func (f fixedPointPipelineFactory) FixedPoint(input treeSpec, maxIterations *Func, steps ...pipelineStep) *FixedPointPipelineSpec {
	return &FixedPointPipelineSpec{
		specSource: sourceOf(f.compiler),
		options:    fixedPointPipeline{input: input, maxIterations: maxIterations},
		steps:      append([]pipelineStep(nil), steps...),
	}
}

func (*FixedPointPipelineSpec) pipelineStep()    {}
func (*FixedPointPipelineSpec) isAnalysis() bool { return false }
func (p *FixedPointPipelineSpec) fixedPointDetails() fixedPointPipeline {
	return p.options
}
func (p *FixedPointPipelineSpec) pipelineDetails() (*Type, []pipelineStep) {
	return p.compiler.Settings, p.steps
}

func (p *FixedPointPipelineSpec) render(ctx stageContext) ([]SourceFile, error) {
	return nil, fmt.Errorf("fixed-point pipeline %s requires a Go and Lean module", ctx.ImportPath)
}

func (p *FixedPointPipelineSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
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
