package generator

import (
	"fmt"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

type ownedSpec interface {
	render(stageContext) ([]SourceFile, error)
	sourceLocation() (specLocation, error)
	producerKey() string
}

func (s specSource) sourceLocation() (specLocation, error) { return s.location() }

// Render renders a spec into another package than its own, without a Lean model.
func (g *Generator) Render(spec any, location StageLocation) ([]SourceFile, error) {
	owned, err := ownerOf(spec)
	if err != nil {
		return nil, err
	}
	compiler := configOf(owned)
	if compiler != (Compiler{}) {
		if err := validateCompiler(compiler); err != nil {
			return nil, err
		}
	}
	ctx := stageContext{StageLocation: location, Compiler: compiler, Host: g.Host}
	if ctx.Dependencies, _, err = dependencyLocations(owned); err != nil {
		return nil, err
	}
	deps, err := dependenciesFor(owned)
	if err != nil {
		return nil, err
	}
	for _, dep := range deps {
		// Without a model of its own, the pass has to name the package of the table.
		if table, ok := dep.spec.(*DefSpec); ok {
			location := ctx.Dependencies[table.producerKey()]
			location.ImportPath += "/model"
			ctx.Dependencies[table.producerKey()] = location
		}
	}
	files, err := owned.render(ctx)
	return specializeDiagnostics(files, compiler, nil), err
}

// dependencyLocations returns the packages of the specs that a spec refers to,
// and which of them have a Lean model.
func dependencyLocations(spec ownedSpec) (locations map[string]stageLocation, modeled map[string]bool, err error) {
	deps, err := dependenciesFor(spec)
	if err != nil {
		return nil, nil, err
	}
	locations, modeled = map[string]stageLocation{}, map[string]bool{}
	for _, dep := range deps {
		if dep.spec == nil || reflect.ValueOf(dep.spec).Kind() == reflect.Pointer && reflect.ValueOf(dep.spec).IsNil() {
			return nil, nil, fmt.Errorf("missing dependency %q", dep.name)
		}
		if configOf(dep.spec) != configOf(spec) {
			return nil, nil, fmt.Errorf("incompatible compiler types in dependency %s", dep.spec.producerKey())
		}
		owner, err := dep.spec.sourceLocation()
		if err != nil {
			return nil, nil, err
		}
		name := dep.name
		if name == "" {
			name = owner.ImportPath
		}
		if previous, ok := locations[name]; ok && previous != owner.StageLocation {
			return nil, nil, fmt.Errorf("conflicting dependencies named %q", name)
		}
		locations[name] = owner.StageLocation
		switch dep.spec.(type) {
		case attributePass, *DefSpec, *ValidationSpec, *LowerSpec, *GraphAnalysisSpec:
			modeled[name] = true
		}
	}
	return locations, modeled, nil
}

func ownerOf(spec any) (ownedSpec, error) {
	switch spec := spec.(type) {
	case *SyntaxSpec:
		return syntaxBuilder{specSource: spec.specSource, spec: spec}, nil
	case ownedSpec:
		return spec, nil
	default:
		return nil, fmt.Errorf("unsupported generation spec %T", spec)
	}
}

type specDependency struct {
	name string
	spec ownedSpec
}

func treeDependency(tree treeSpec) (ownedSpec, error) {
	switch tree := tree.(type) {
	case *SyntaxSpec:
		return syntaxBuilder{specSource: tree.specSource, spec: tree}, nil
	case ownedSpec:
		return tree, nil
	default:
		return nil, fmt.Errorf("missing upstream tree spec")
	}
}

func dependenciesFor(spec ownedSpec) ([]specDependency, error) {
	var upstream treeSpec
	var dependencies []specDependency
	switch spec := spec.(type) {
	case pipelineDescription:
		_, steps := spec.pipelineDetails()
		dependencies = append(dependencies, executableDependencies(steps)...)
		input, _, _, role := treePipelineOptions(spec)
		if role != "" {
			if input == nil || reflect.ValueOf(input).Kind() == reflect.Pointer && reflect.ValueOf(input).IsNil() {
				return nil, fmt.Errorf("%s pipeline requires an input tree spec", role)
			}
			if _, attributed := attrTreeInput(input); !attributed {
				upstream = input
			} else if tree, ok := input.(attributePass); ok {
				upstream = tree.attributePass()
			}
		}
	case *ParserSpec:
		return dependenciesFor(spec.syntaxBuilder)
	case syntaxBuilder:
		if spec.parser {
			ast, err := treeDependency(spec.spec)
			if err != nil {
				return nil, err
			}
			dependencies = append(dependencies, specDependency{"syntax", ast})
		}
	case attributePass:
		pass := spec.attributePass()
		upstream = pass.upstream
		for _, ref := range pass.indices {
			if producer, ok := ref.producer.(ownedSpec); ok {
				dependencies = append(dependencies, specDependency{spec: producer})
			}
		}
		for _, rule := range pass.rules {
			if rule.table.spec != nil {
				dependencies = append(dependencies, specDependency{rule.table.stage, rule.table.spec})
			}
		}
	case *DefSpec:
		upstream = spec.upstream
	case *ValidationSpec:
		upstream = spec.upstream
	case *LowerSpec:
		upstream = spec.upstream
		dependencies = append(dependencies, specDependency{spec: spec.ir})
		for _, rule := range spec.rules {
			dependencies = append(dependencies, lowerDependencies(rule.expr)...)
		}
	case *TransformSpec:
		upstream = spec.upstream
		for _, rule := range spec.rules.entries {
			if index, ok := rule.index.spec.(ownedSpec); ok {
				dependencies = append(dependencies, specDependency{rule.index.stage, index})
			}
		}
	case *GraphProjectionSpec:
		upstream = spec.upstream
		dependencies = append(dependencies, specDependency{spec.graphStage, spec.graph})
	case *GraphAnalysisSpec:
		dependencies = append(dependencies, specDependency{spec.graphStage, spec.graph})
	}
	if upstream != nil {
		owner, err := treeDependency(upstream)
		if err != nil {
			return nil, err
		}
		dependencies = append(dependencies, specDependency{spec: owner})
	}
	return dependencies, nil
}

func executableDependencies(steps []pipelineStep) []specDependency {
	var dependencies []specDependency
	for _, step := range steps {
		if owned, ok := step.(ownedSpec); ok {
			dependencies = append(dependencies, specDependency{spec: owned})
		}
	}
	return dependencies
}

func lowerDependencies(arg lowerArg) []specDependency {
	var deps []specDependency
	switch value := arg.value.(type) {
	case tableInput:
		deps = append(deps, specDependency{value.stage, value.spec})
	case indexInput:
		if index, ok := value.spec.(ownedSpec); ok {
			deps = append(deps, specDependency{value.stage, index})
		}
	}
	for _, child := range arg.args {
		deps = append(deps, lowerDependencies(child)...)
	}
	return deps
}

// Generator renders the specs of one run. Specs come after their dependencies.
type Generator struct {
	Host Host
}

// Output holds the files of one spec, relative to the directory of a package.
type Output struct {
	Location Location
	Files    []SourceFile
}

// Generate renders the Go and Lean files of a spec.
func (g *Generator) Generate(spec any) (Output, error) {
	if tree, ok := spec.(*AttrTreeSpec); ok {
		location, files, err := tree.generateTree()
		return Output{location, files}, err
	}
	owned, err := ownerOf(spec)
	if err != nil {
		return Output{}, err
	}
	location, err := owned.sourceLocation()
	if err != nil {
		return Output{}, err
	}
	files, err := g.generate(owned, location)
	return Output{location, files}, err
}

func (g *Generator) generate(spec ownedSpec, location specLocation) ([]SourceFile, error) {
	compiler := configOf(spec)
	if err := validateCompiler(compiler); err != nil {
		return nil, err
	}
	compiler.Module = location.Module
	for _, typ := range []*Type{compiler.Settings, compiler.Diagnostic} {
		if typ.PkgPath() != location.Module && !strings.HasPrefix(typ.PkgPath(), location.Module+"/") {
			return nil, fmt.Errorf("compiler runtime type %s must be declared in Go module %s", typ, location.Module)
		}
	}
	ctx := stageContext{
		StageLocation: location.StageLocation,
		Compiler:      compiler,
		Host:          g.Host,
	}
	dependencies, modeled, err := dependencyLocations(spec)
	if err != nil {
		return nil, err
	}
	for _, dep := range dependencies {
		if dep.ImportPath == location.ImportPath {
			return nil, fmt.Errorf("%s depends on itself", location.ImportPath)
		}
	}
	ctx.Dependencies = dependencies
	// Packages that declare types of a schema are dependencies too.
	declare := func(pkg string) {
		relative, local := strings.CutPrefix(pkg, location.Module+"/")
		if local && pkg != location.ImportPath {
			ctx.Dependencies[pkg] = stageLocation{
				Package: path.Base(pkg), ImportPath: pkg,
				OutputDir: filepath.Join(location.Root, filepath.FromSlash(relative)),
			}
		}
	}
	if graph, ok := spec.(*GraphIRSpec); ok {
		for _, vertex := range graph.vertices {
			if vertex.def == nil {
				continue
			}
			for _, field := range vertex.def.allFields() {
				if field.typ != nil {
					declare(strings.TrimSuffix(field.typ.PkgPath(), "/model"))
				}
			}
		}
	}
	if syntax, ok := spec.(syntaxBuilder); ok && !syntax.parser {
		for _, rule := range syntax.spec.rules {
			for _, symbol := range rule.symbols {
				if symbol.terminal != nil && symbol.terminal.typ != nil {
					declare(symbol.terminal.typ.PkgPath())
				}
			}
		}
	}
	model := leanPassModel{module: location.Module, ctx: ctx, modeledStages: modeled}
	build := func() ([]SourceFile, error) { return spec.render(ctx) }
	if builder, ok := spec.(interface {
		generate(stageContext, *leanPassModel) ([]SourceFile, error)
	}); ok {
		if syntax, ok := spec.(syntaxBuilder); !ok || syntax.parser {
			layout, err := readLakeLayout(location.Root)
			if err != nil {
				return nil, err
			}
			model.layout = layout
			build = func() ([]SourceFile, error) { return builder.generate(ctx, &model) }
		}
	}
	pass, isAttribute := spec.(attributePass)
	if isAttribute {
		attribute := pass.attributePass()
		if attribute.tree == nil {
			return nil, fmt.Errorf("attribute pass requires an output tree")
		}
		owner, err := attribute.tree.stageLocation()
		if err != nil {
			return nil, err
		}
		if owner.StageLocation != location.StageLocation {
			return nil, fmt.Errorf("attribute tree for %s must be declared in its tree package", location.ImportPath)
		}
	}
	files, err := build()
	if err != nil {
		return nil, err
	}
	files = specializeDiagnostics(files, compiler, model.layout)
	if model.layout != nil && model.layout.err != nil {
		return nil, model.layout.err
	}
	for _, file := range files {
		if strings.HasSuffix(file.Filename, ".lean") {
			if _, _, err := model.layout.locate(filepath.FromSlash(location.relative())); err != nil {
				return nil, err
			}
		}
	}
	if isAttribute {
		// The tree package already generated these declarations for the helpers.
		files = slices.DeleteFunc(files, func(file SourceFile) bool { return file.Filename == "model/types_gen.go" })
	}
	return files, nil
}

// relative returns the directory of the package in its module.
func (l Location) relative() string {
	if l.ImportPath == l.Module {
		return "."
	}
	return strings.TrimPrefix(l.ImportPath, l.Module+"/")
}
