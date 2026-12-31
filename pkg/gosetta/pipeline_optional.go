//go:build gosetta

package gosetta

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"net/url"
	"reflect"
	"runtime"
	"strings"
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

func treePipelineOptions(spec any) (treeSpec, any, reflect.Type, string) {
	switch spec := spec.(type) {
	case optionalPipelineDescription:
		options := spec.optionalDetails()
		return options.input, options.enabled, reflect.TypeFor[bool](), "optional"
	case fixedPointPipelineDescription:
		options := spec.fixedPointDetails()
		return options.input, options.maxIterations, reflect.TypeFor[uint](), "fixed-point"
	default:
		return nil, nil, nil, ""
	}
}

func resolveOptionalPredicate(fn any, settings reflect.Type) (settingsCallable, error) {
	return resolveSettingsCallable(fn, settings, reflect.TypeFor[bool](), "optional predicate")
}

func resolveSettingsCallable(fn any, settings, result reflect.Type, role string) (settingsCallable, error) {
	raw, typ, err := attrFunction(fn)
	if err != nil || typ != reflect.FuncOf([]reflect.Type{settings}, []reflect.Type{result}, false) {
		return settingsCallable{}, fmt.Errorf("%s must be an exported function or settings method expression of type func(%s) %s", role, settings, result)
	}
	name, err := url.PathUnescape(raw)
	if err != nil {
		return settingsCallable{}, fmt.Errorf("invalid %s name %q: %w", role, raw, err)
	}
	i := strings.LastIndexByte(name, '.')
	pkg, function := name[:i], name[i+1:]
	if !token.IsIdentifier(function) || !token.IsExported(function) {
		return settingsCallable{}, fmt.Errorf("%s %s must be exported", role, name)
	}
	predicate := settingsCallable{pkg: pkg, function: function}
	if method, ok := settings.MethodByName(function); ok &&
		method.Func.Pointer() == reflect.ValueOf(fn).Pointer() &&
		pkg == settings.PkgPath()+"."+settings.Name() {
		predicate.pkg, predicate.receiver = settings.PkgPath(), settings.Name()
	}
	pc := reflect.ValueOf(fn).Pointer()
	file, _ := runtime.FuncForPC(pc).FileLine(pc)
	syntax, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
	if err != nil {
		return settingsCallable{}, fmt.Errorf("read %s %s: %w", role, name, err)
	}
	for _, decl := range syntax.Decls {
		function, ok := decl.(*ast.FuncDecl)
		if !ok || function.Name.Name != predicate.function {
			continue
		}
		if function.Recv != nil {
			receiver, ok := function.Recv.List[0].Type.(*ast.Ident)
			if !ok || receiver.Name != predicate.receiver {
				continue
			}
		} else if predicate.receiver != "" {
			continue
		}
		if function.Doc != nil {
			for _, comment := range function.Doc.List {
				if comment.Text == "//golean:export" {
					return predicate, nil
				}
			}
		}
		break
	}
	return settingsCallable{}, fmt.Errorf("%s %s must be directly declared with //golean:export", role, name)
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
