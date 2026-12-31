//go:build gosetta

package gosetta

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/constant"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
)

const diagnosticsImport = "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
const transformImport = "github.com/frederik-jatzkowski/gosetta/pkg/transform"

type pipelineValue struct {
	typ      types.Type
	goRef    string
	lean     string
	producer string
}

type pipelineCall struct {
	owner     specLocation
	entry     string
	step      pipelineStep
	settings  bool
	fallible  bool
	transform bool
	tracked   bool
	inputs    []pipelineValue
	output    types.Type
	primary   pipelineValue
	side      pipelineValue
	published []pipelineValue
	external  []pipelineValue
	contracts []pipelineContract
}

type pipelineResolver struct {
	settings   reflect.Type
	diagnostic reflect.Type
	loader     types.Importer
	input      pipelineValue
	calls      []pipelineCall
	analysis   bool
	external   []pipelineValue
	results    []pipelineValue
	treeDriver *treePipelineDriver
}

func pipelineOwners(steps []pipelineStep, settings, diagnostic reflect.Type) ([]specLocation, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("pipeline requires at least one step")
	}
	var owners []specLocation
	for _, step := range steps {
		if step == nil || reflect.ValueOf(step).Kind() == reflect.Pointer && reflect.ValueOf(step).IsNil() {
			return nil, fmt.Errorf("pipeline contains a missing step")
		}
		if configOf(step).Diagnostic != diagnostic {
			return nil, fmt.Errorf("pipeline step %T has incompatible compiler diagnostics", step)
		}
		owned, ok := step.(ownedSpec)
		if !ok {
			return nil, fmt.Errorf("invalid pipeline step %T", step)
		}
		if child, ok := owned.(pipelineDescription); ok {
			typ, _ := child.pipelineDetails()
			if typ != settings {
				return nil, fmt.Errorf("child pipeline settings %s do not match %s", typ, settings)
			}
		}
		owner, err := owned.sourceLocation()
		if err != nil {
			return nil, err
		}
		owners = append(owners, owner)
	}
	return owners, nil
}

func loadPipelinePackages(root string, owners []specLocation) (types.Importer, error) {
	args := []string{"list", "-deps", "-export", "-json"}
	var paths []string
	for _, owner := range owners {
		if !slices.Contains(paths, owner.ImportPath) {
			paths = append(paths, owner.ImportPath)
		}
	}
	command := exec.Command("go", append(args, paths...)...)
	command.Dir = root
	command.Env = append(os.Environ(), "GOWORK=off")
	raw, err := command.Output()
	if err != nil {
		var failure *exec.ExitError
		if errors.As(err, &failure) {
			return nil, fmt.Errorf("load pipeline prerequisites %s: %w\n%s", strings.Join(paths, ", "), err, failure.Stderr)
		}
		return nil, err
	}
	exports := make(map[string]string)
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	for {
		var pkg struct{ ImportPath, Export string }
		if err := decoder.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		exports[pkg.ImportPath] = pkg.Export
	}
	return importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		if exports[path] == "" {
			return nil, fmt.Errorf("no generated Go interface for %s", path)
		}
		return os.Open(exports[path])
	}), nil
}

func (r *pipelineResolver) resolve(steps []pipelineStep, current pipelineValue, available []pipelineValue) (pipelineValue, []pipelineValue, error) {
	for _, step := range steps {
		owned := step.(ownedSpec)
		owner, err := owned.sourceLocation()
		if err != nil {
			return pipelineValue{}, nil, err
		}
		call, signature, err := r.signature(step, owner)
		if err != nil {
			return pipelineValue{}, nil, fmt.Errorf("%s: %w", owner.ImportPath, err)
		}
		params := signature.Params()
		first := 0
		if call.settings {
			first++
		}
		if params.Len() <= first {
			return pipelineValue{}, nil, fmt.Errorf("%s has no primary input", owner.ImportPath)
		}
		if current.typ == nil {
			r.input = pipelineValue{typ: params.At(first).Type(), goRef: "input", lean: "input"}
			current = r.input
		}
		if want := params.At(first).Type(); !types.Identical(current.typ, want) {
			return pipelineValue{}, nil, fmt.Errorf("%s takes %s, but the current value is %s", owner.ImportPath, want, current.typ)
		}
		call.inputs = append(call.inputs, current)
		dependencies, err := dependenciesFor(owned)
		if err != nil {
			return pipelineValue{}, nil, err
		}
		for i := first + 1; i < params.Len(); i++ {
			want := params.At(i).Type()
			var producers []string
			if call.published != nil {
				producers = []string{call.external[i-first-1].producer}
			} else {
				for _, dep := range dependencies {
					producers = append(producers, dep.spec.producerKey())
				}
			}
			var matches []pipelineValue
			for _, value := range available {
				if types.Identical(value.typ, want) && slices.Contains(producers, value.producer) {
					matches = append(matches, value)
				}
			}
			if len(matches) == 0 && r.analysis {
				if call.published == nil {
					producers = r.externalProducers(dependencies, want)
				}
				if len(producers) == 1 {
					matches = []pipelineValue{r.externalInput(producers[0], want)}
				} else {
					return pipelineValue{}, nil, fmt.Errorf("%s input %s has %d declared external producers of %s", owner.ImportPath, params.At(i).Name(), len(producers), want)
				}
			}
			if len(matches) != 1 {
				return pipelineValue{}, nil, fmt.Errorf("%s input %s has %d earlier producers of %s", owner.ImportPath, params.At(i).Name(), len(matches), want)
			}
			call.inputs = append(call.inputs, matches[0])
		}
		r.calls = append(r.calls, call)
		if call.published != nil {
			available = append(available, call.published...)
			continue
		}
		current = call.primary
		if call.side.typ != nil {
			available = append(append([]pipelineValue(nil), available...), call.side)
		}
	}
	return current, available, nil
}

func (r *pipelineResolver) externalInput(producer string, typ types.Type) pipelineValue {
	for _, input := range r.external {
		if input.producer == producer && types.Identical(input.typ, typ) {
			return input
		}
	}
	name := fmt.Sprintf("input%d", len(r.external))
	input := pipelineValue{typ: typ, goRef: name, lean: name, producer: producer}
	r.external = append(r.external, input)
	return input
}

func (r *pipelineResolver) externalProducers(deps []specDependency, want types.Type) []string {
	var producers []string
	for _, dep := range deps {
		step, ok := dep.spec.(pipelineStep)
		if !ok {
			continue
		}
		owner, err := dep.spec.sourceLocation()
		if err != nil {
			continue
		}
		call, _, err := r.signature(step, owner)
		if err != nil {
			continue
		}
		for _, value := range append([]pipelineValue{call.primary, call.side}, call.published...) {
			if value.typ != nil && types.Identical(value.typ, want) && !slices.Contains(producers, value.producer) {
				producers = append(producers, value.producer)
			}
		}
	}
	return producers
}

func (r *pipelineResolver) published(available []pipelineValue) []pipelineValue {
	for _, call := range r.calls {
		if call.primary.typ != nil && !slices.ContainsFunc(available, func(value pipelineValue) bool {
			return value.goRef == call.primary.goRef
		}) {
			available = append(available, call.primary)
		}
	}
	return available
}

func (r *pipelineResolver) signature(step pipelineStep, owner specLocation) (pipelineCall, *types.Signature, error) {
	pkg, err := r.loader.Import(owner.ImportPath)
	if err != nil {
		return pipelineCall{}, nil, err
	}
	child, childPipeline := step.(pipelineDescription)
	call := pipelineCall{owner: owner, entry: "Run", step: step, settings: childPipeline}
	if _, parse := step.(*ParserSpec); parse {
		call.entry = "Parse"
	}
	fn, ok := pkg.Scope().Lookup(call.entry).(*types.Func)
	if !ok {
		return call, nil, fmt.Errorf("missing generated %s entry; run this package's gosettagen command", call.entry)
	}
	signature := fn.Signature()
	if signature.Results().Len() != 1 {
		return call, nil, fmt.Errorf("%s must return one result", call.entry)
	}
	if call.settings && (signature.Params().Len() == 0 || !matchesSettings(signature.Params().At(0).Type(), r.settings)) {
		return call, nil, fmt.Errorf("%s has stale or incompatible build settings", call.entry)
	}
	call.output = signature.Results().At(0).Type()
	if named, ok := types.Unalias(call.output).(*types.Named); ok {
		switch {
		case named.Obj().Pkg().Path() == leanImport && named.Obj().Name() == "Result":
			call.fallible = true
			if !isDiagnostics(named.TypeArgs().At(1), r.diagnostic) {
				return call, nil, fmt.Errorf("%s returns %s instead of the compiler diagnostics list", call.entry, named.TypeArgs().At(1))
			}
			call.output = named.TypeArgs().At(0)
		case named.Obj().Pkg().Path() == transformImport && named.Obj().Name() == "Step":
			call.transform = true
			call.output = named.TypeArgs().At(0)
		}
	}
	id := fmt.Sprintf("value%d", len(r.calls))
	if childPipeline && child.isAnalysis() {
		producer := func(name string) (string, error) {
			value, ok := pkg.Scope().Lookup(name).(*types.Const)
			if !ok || value.Val().Kind() != constant.String || constant.StringVal(value.Val()) == "" {
				return "", fmt.Errorf("stale analysis interface: missing %s", name)
			}
			return constant.StringVal(value.Val()), nil
		}
		record, ok := call.output.Underlying().(*types.Struct)
		if !call.fallible || !ok || record.NumFields() == 0 || signature.Params().Len() < 2 {
			return call, nil, fmt.Errorf("stale analysis interface: expected typed Run inputs and results")
		}
		for i := 2; i < signature.Params().Len(); i++ {
			key, err := producer(fmt.Sprintf("AnalysisInput%dProducer", i-2))
			if err != nil {
				return call, nil, err
			}
			call.external = append(call.external, pipelineValue{typ: signature.Params().At(i).Type(), producer: key})
		}
		for i := 0; i < record.NumFields(); i++ {
			field := record.Field(i)
			name := fmt.Sprintf("Value%d", i)
			if field.Name() != name {
				return call, nil, fmt.Errorf("stale analysis interface: expected result field %s", name)
			}
			key, err := producer("Analysis" + name + "Producer")
			if err != nil {
				return call, nil, err
			}
			call.published = append(call.published, pipelineValue{typ: field.Type(), goRef: id + "." + name, lean: fmt.Sprintf("%s.value%d", id, i), producer: key})
		}
		return call, signature, nil
	}
	if childPipeline && !r.analysis {
		tracked, ok := pkg.Scope().Lookup("RunTracked").(*types.Func)
		if !ok || !validTrackedSignature(signature, tracked.Signature()) {
			return call, nil, fmt.Errorf("stale pipeline interface: regenerate this package to obtain a compatible RunTracked entry")
		}
		call.tracked = true
	}
	producer := step.(ownedSpec).producerKey()
	call.primary = pipelineValue{typ: call.output, goRef: id, lean: id, producer: producer}
	if attr, ok := step.(attributePass); ok {
		index, err := attrIndexOf(attr.attributePass())
		if err != nil {
			return call, nil, err
		}
		if index.key != nil {
			fields, ok := call.output.Underlying().(*types.Struct)
			if !ok || fields.NumFields() != 2 || fields.Field(0).Name() != "Program" || fields.Field(1).Name() != "Index" {
				return call, nil, fmt.Errorf("stale indexed attribute result; expected Program and Index")
			}
			call.primary = pipelineValue{typ: fields.Field(0).Type(), goRef: id + ".Program", lean: id + ".«field:Program»", producer: producer}
			call.side = pipelineValue{typ: fields.Field(1).Type(), goRef: id + ".Index", lean: id + ".«field:Index»", producer: producer}
		}
	}
	return call, signature, nil
}

func validTrackedSignature(run, tracked *types.Signature) bool {
	if !types.Identical(run.Params(), tracked.Params()) || run.Variadic() != tracked.Variadic() ||
		run.Results().Len() != 1 || tracked.Results().Len() != 1 {
		return false
	}
	result := func(sig *types.Signature) *types.Named {
		named, _ := types.Unalias(sig.Results().At(0).Type()).(*types.Named)
		if named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == leanImport &&
			named.Obj().Name() == "Result" && named.TypeArgs().Len() == 2 {
			return named
		}
		return nil
	}
	plain, withStep := result(run), result(tracked)
	if plain == nil || withStep == nil || !types.Identical(plain.TypeArgs().At(1), withStep.TypeArgs().At(1)) {
		return false
	}
	step, _ := types.Unalias(withStep.TypeArgs().At(0)).(*types.Named)
	return step != nil && step.Obj().Pkg() != nil && step.Obj().Pkg().Path() == transformImport &&
		step.Obj().Name() == "Step" && step.TypeArgs().Len() == 1 && types.Identical(step.TypeArgs().At(0), plain.TypeArgs().At(0))
}

func matchesSettings(goType types.Type, settings reflect.Type) bool {
	if named, ok := types.Unalias(goType).(*types.Named); ok {
		return named.Obj().Name() == settings.Name() && named.Obj().Pkg().Path() == settings.PkgPath()
	}
	return settings.PkgPath() == "" && goType.String() == settings.String()
}

func isDiagnostics(typ types.Type, diagnostic reflect.Type) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok || named.Obj().Pkg().Path() != leanImport || named.Obj().Name() != "List" || named.TypeArgs().Len() != 1 {
		return false
	}
	entry, ok := types.Unalias(named.TypeArgs().At(0)).(*types.Named)
	return ok && entry.Obj().Pkg().Path() == diagnostic.PkgPath() && entry.Obj().Name() == diagnostic.Name()
}
