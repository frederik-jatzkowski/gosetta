package generator

import (
	"fmt"
	"go/token"
	"go/types"
	"reflect"
)

type optionalPipelineDescription interface {
	optionalDetails() optionalPipeline
}

type optionalPipeline struct {
	input   treeSpec
	enabled any
}

type settingsCallable struct {
	pkg, packageName, function, receiver string
}

type treePipelineDriver struct {
	callback   settingsCallable
	iterative  bool
	projection *treeProjection
}

// treePipelineOptions also returns the result type of the settings callback.
func treePipelineOptions(spec any) (treeSpec, any, string, string) {
	switch spec := spec.(type) {
	case optionalPipelineDescription:
		options := spec.optionalDetails()
		return options.input, options.enabled, "bool", "optional"
	case fixedPointPipelineDescription:
		options := spec.fixedPointDetails()
		return options.input, options.maxIterations, "uint", "fixed-point"
	default:
		return nil, nil, "", ""
	}
}

func resolveSettingsCallable(value any, settings *Type, result, role string) (settingsCallable, error) {
	fn, err := attrFunction(value)
	if err != nil || fn.Type.IsVariadic() || fn.Type.NumIn() != 1 || fn.Type.In(0) != settings || fn.Type.NumOut() != 1 || !fn.Type.Out(0).is(result) ||
		fn.Receiver != nil && fn.Receiver != settings {
		return settingsCallable{}, fmt.Errorf("%s must be an exported function or settings method expression of type func(%s) %s", role, settings, result)
	}
	if !token.IsExported(fn.Name) {
		return settingsCallable{}, fmt.Errorf("%s %s must be exported", role, fn.qualifiedName())
	}
	if !fn.Exported {
		return settingsCallable{}, fmt.Errorf("%s %s must be directly declared with //golean:export", role, fn.qualifiedName())
	}
	callable := settingsCallable{pkg: fn.Package, function: fn.Name}
	if fn.Receiver != nil {
		callable.receiver = fn.Receiver.Name()
	}
	return callable, nil
}

func (p settingsCallable) goName(r *attrRender) string {
	prefix := r.qualifier(p.pkg)
	if p.receiver != "" {
		prefix += p.receiver + "."
	}
	return prefix + p.function
}

func (p settingsCallable) leanName() string {
	name := p.function
	if p.receiver != "" {
		name = p.receiver + "$" + name
	}
	return leanGoName(p.pkg, name)
}

type pipelineTree struct {
	pkg, root, moduleStem string
	sorts                 []attrSort
}

func describePipelineTree(spec treeSpec) (pipelineTree, error) {
	if spec == nil || reflect.ValueOf(spec).Kind() == reflect.Pointer && reflect.ValueOf(spec).IsNil() {
		return pipelineTree{}, fmt.Errorf("optional pipeline requires an input tree spec")
	}
	root, sorts, err := spec.treeSchema(&attrRender{imports: make(map[string]string)})
	if err != nil {
		return pipelineTree{}, err
	}
	if tree, ok := attrTreeInput(spec); ok {
		location, err := tree.stageLocation()
		return pipelineTree{pkg: location.ImportPath + "/model", root: root, moduleStem: location.Package + "model", sorts: sorts}, err
	}
	owner, err := treeDependency(spec)
	if err != nil {
		return pipelineTree{}, err
	}
	location, err := owner.sourceLocation()
	return pipelineTree{pkg: location.ImportPath, root: root, moduleStem: location.Package, sorts: sorts}, err
}

func (t pipelineTree) matches(typ types.Type) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == t.pkg && named.Obj().Name() == t.root
}

func pipelineTreeCandidates(steps []pipelineStep) []treeSpec {
	var candidates []treeSpec
	for _, step := range steps {
		switch step := step.(type) {
		case attributePass:
			candidates = append(candidates, step.attributePass())
		case *TransformSpec:
			candidates = append(candidates, step.upstream)
		case *ValidationSpec:
			candidates = append(candidates, step.upstream)
		case optionalPipelineDescription:
			candidates = append(candidates, step.optionalDetails().input)
		case fixedPointPipelineDescription:
			candidates = append(candidates, step.fixedPointDetails().input)
		case pipelineDescription:
			_, children := step.pipelineDetails()
			candidates = append(candidates, pipelineTreeCandidates(children)...)
		}
	}
	return candidates
}

func treePipelineProjection(input treeSpec, declared pipelineTree, output types.Type, steps []pipelineStep, role string) (*treeProjection, error) {
	if declared.matches(output) {
		return nil, nil
	}
	for _, candidate := range pipelineTreeCandidates(steps) {
		for tree, ok := attrTreeInput(candidate); ok; tree, ok = attrTreeInput(candidate) {
			attributed, err := describePipelineTree(candidate)
			if err != nil {
				return nil, err
			}
			candidate = tree.input
			if !attributed.matches(output) {
				continue
			}
			for ancestor := candidate; ancestor != nil; {
				if sameAttrUpstream(input, ancestor) {
					return &treeProjection{from: attributed, to: declared}, nil
				}
				parent, ok := attrTreeInput(ancestor)
				if !ok {
					break
				}
				ancestor = parent.input
			}
			break
		}
	}
	return nil, fmt.Errorf("%s pipeline returns %s, which is not the input tree %s.%s or an attributed descendant", role, output, declared.pkg, declared.root)
}
