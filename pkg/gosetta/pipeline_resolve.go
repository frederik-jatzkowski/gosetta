//go:build gosetta

package gosetta

import (
	"encoding/json"
	"errors"
	"fmt"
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
	inputs    []pipelineValue
	output    types.Type
	primary   pipelineValue
	side      pipelineValue
}

type pipelineResolver struct {
	settings   reflect.Type
	diagnostic reflect.Type
	loader     types.Importer
	input      pipelineValue
	calls      []pipelineCall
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
			analysis, ok := step.(pipelineDescription)
			if !ok {
				return nil, fmt.Errorf("invalid pipeline step %T", step)
			}
			typ, children := analysis.pipelineDetails()
			if typ != settings {
				return nil, fmt.Errorf("analysis settings %s do not match pipeline settings %s", typ, settings)
			}
			nested, err := pipelineOwners(children, settings, diagnostic)
			if err != nil {
				return nil, err
			}
			owners = append(owners, nested...)
			continue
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
		owned, ok := step.(ownedSpec)
		if !ok {
			_, analysis := step.(pipelineDescription).pipelineDetails()
			firstCall := len(r.calls)
			_, analysisValues, err := r.resolve(analysis, current, available)
			if err != nil {
				return pipelineValue{}, nil, err
			}
			if current.typ == nil {
				current = r.input
			}
			available = analysisValues
			for _, call := range r.calls[firstCall:] {
				if !slices.ContainsFunc(available, func(value pipelineValue) bool {
					return value.goRef == call.primary.goRef
				}) {
					available = append(available, call.primary)
				}
			}
			continue
		}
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
			var matches []pipelineValue
			for _, value := range available {
				if types.Identical(value.typ, want) && slices.ContainsFunc(dependencies, func(dep specDependency) bool {
					return dep.spec.producerKey() == value.producer
				}) {
					matches = append(matches, value)
				}
			}
			if len(matches) != 1 {
				return pipelineValue{}, nil, fmt.Errorf("%s input %s has %d earlier producers of %s", owner.ImportPath, params.At(i).Name(), len(matches), want)
			}
			call.inputs = append(call.inputs, matches[0])
		}
		r.calls = append(r.calls, call)
		current = call.primary
		if call.side.typ != nil {
			available = append(append([]pipelineValue(nil), available...), call.side)
		}
	}
	return current, available, nil
}

func (r *pipelineResolver) signature(step pipelineStep, owner specLocation) (pipelineCall, *types.Signature, error) {
	pkg, err := r.loader.Import(owner.ImportPath)
	if err != nil {
		return pipelineCall{}, nil, err
	}
	_, child := step.(pipelineDescription)
	call := pipelineCall{owner: owner, entry: "Run", step: step, settings: child}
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
	producer := step.(ownedSpec).producerKey()
	call.primary = pipelineValue{typ: call.output, goRef: id, lean: id, producer: producer}
	if attr, ok := step.(*AttrSpec); ok {
		index, err := attrIndexOf(attr)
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
