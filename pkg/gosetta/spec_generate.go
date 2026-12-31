//go:build gosetta

package gosetta

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
)

type stageContext = specgen.Context
type stageLocation = specgen.StageLocation

type ownedSpec interface {
	render(stageContext) ([]SourceFile, error)
	sourceLocation() (specLocation, error)
	producerKey() string
}

func init() {
	specgen.Render = renderSpec
}

func renderSpec(spec any, ctx stageContext) ([]SourceFile, error) {
	switch spec := spec.(type) {
	case *SyntaxSpec:
		return syntaxBuilder{spec: spec}.render(ctx)
	case ownedSpec:
		ctx.Compiler = configOf(spec)
		files, err := spec.render(ctx)
		return specializeDiagnostics(files, ctx.Compiler, nil), err
	default:
		return nil, fmt.Errorf("unsupported generation spec %T", spec)
	}
}

func (s specSource) sourceLocation() (specLocation, error) { return s.location() }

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

func generateOwned(spec ownedSpec) error {
	compiler := configOf(spec)
	if err := validateCompiler(compiler); err != nil {
		return err
	}
	location, err := spec.sourceLocation()
	if err != nil {
		return err
	}
	compiler.Module = location.module
	for _, typ := range []reflect.Type{compiler.Settings, compiler.Diagnostic} {
		if typ.PkgPath() != location.module && !strings.HasPrefix(typ.PkgPath(), location.module+"/") {
			return fmt.Errorf("compiler runtime type %s must be declared in Go module %s", typ, location.module)
		}
	}
	ctx := stageContext{
		StageLocation: location.StageLocation,
		Compiler:      compiler,
		Dependencies:  make(map[string]stageLocation),
	}
	modeled := make(map[string]bool)
	deps, err := dependenciesFor(spec)
	if err != nil {
		return err
	}
	for _, dep := range deps {
		if dep.spec == nil || reflect.ValueOf(dep.spec).Kind() == reflect.Pointer && reflect.ValueOf(dep.spec).IsNil() {
			return fmt.Errorf("%s: missing dependency %q", location.ImportPath, dep.name)
		}
		if dependencyCompiler := configOf(dep.spec); dependencyCompiler != configOf(spec) {
			return fmt.Errorf("%s has incompatible compiler types in dependency %s", location.ImportPath, dep.spec.producerKey())
		}
		owner, err := dep.spec.sourceLocation()
		if err != nil {
			return err
		}
		if owner.ImportPath == location.ImportPath {
			return fmt.Errorf("%s depends on itself", location.ImportPath)
		}
		name := dep.name
		if name == "" {
			name = owner.ImportPath
		}
		if previous, ok := ctx.Dependencies[name]; ok && previous != owner.StageLocation {
			return fmt.Errorf("%s: conflicting dependencies named %q", location.ImportPath, name)
		}
		ctx.Dependencies[name] = owner.StageLocation
		switch dep.spec.(type) {
		case attributePass, *DefSpec, *ValidationSpec, *LowerSpec, *GraphAnalysisSpec:
			modeled[name] = true
		}
	}
	if graph, ok := spec.(*GraphIRSpec); ok {
		for _, vertex := range graph.vertices {
			if vertex.def == nil {
				continue
			}
			for _, field := range vertex.def.allFields() {
				if field.typ == nil {
					continue
				}
				pkg := strings.TrimSuffix(field.typ.PkgPath(), "/model")
				relative, withinModule := strings.CutPrefix(pkg, location.module+"/")
				if withinModule && pkg != location.ImportPath {
					ctx.Dependencies[pkg] = stageLocation{
						Package: path.Base(pkg), ImportPath: pkg,
						OutputDir: filepath.Join(location.root, filepath.FromSlash(relative)),
					}
				}
			}
		}
	}
	if syntax, ok := spec.(syntaxBuilder); ok && !syntax.parser {
		for _, rule := range syntax.spec.rules {
			for _, symbol := range rule.symbols {
				if symbol.terminal != nil && symbol.terminal.typ != nil {
					pkg := symbol.terminal.typ.PkgPath()
					relative, local := strings.CutPrefix(pkg, location.module+"/")
					if local && pkg != location.ImportPath {
						ctx.Dependencies[pkg] = stageLocation{
							Package: path.Base(pkg), ImportPath: pkg,
							OutputDir: filepath.Join(location.root, filepath.FromSlash(relative)),
						}
					}
				}
			}
		}
	}
	interfaces, err := prerequisiteInterfaces(location, ctx.Dependencies, compiler)
	if err != nil {
		return err
	}
	model := leanPassModel{module: location.module, ctx: ctx, modeledStages: modeled}
	build := func() ([]SourceFile, error) { return spec.render(ctx) }
	update := gowriter.Update
	if builder, ok := spec.(interface {
		generate(stageContext, *leanPassModel) ([]SourceFile, error)
	}); ok {
		if syntax, ok := spec.(syntaxBuilder); !ok || syntax.parser {
			layout, err := readLakeLayout(location.root)
			if err != nil {
				return err
			}
			model.layout = layout
			build = func() ([]SourceFile, error) { return builder.generate(ctx, &model) }
			update = gowriter.UpdatePassModel
		}
	}
	pass, isAttribute := spec.(attributePass)
	if isAttribute {
		attribute := pass.attributePass()
		if attribute.tree == nil {
			return fmt.Errorf("attribute pass requires an output tree")
		}
		owner, err := attribute.tree.stageLocation()
		if err != nil {
			return err
		}
		if owner.StageLocation != location.StageLocation {
			return fmt.Errorf("attribute tree for %s must be declared in its tree package", location.ImportPath)
		}
		update = gowriter.UpdateAttributePass
	}
	var roots []string
	render := func() ([]SourceFile, error) {
		files, err := build()
		if err != nil {
			return nil, err
		}
		files = specializeDiagnostics(files, compiler, model.layout)
		if model.layout != nil && model.layout.err != nil {
			return nil, model.layout.err
		}
		for i, file := range files {
			if file.Filename == "pass_gen.go" || file.Filename == "parser_gen.go" {
				const header = "// Code generated by gosetta. DO NOT EDIT."
				if strings.HasPrefix(file.Source, header) {
					files[i].Source = header + "\n\n//go:build !gosettagen\n" + strings.TrimPrefix(file.Source, header)
				}
			}
			switch file.Filename {
			case "spec_gen.lean", "pass_gen.lean":
				relative := strings.TrimPrefix(location.ImportPath, location.module+"/")
				if location.ImportPath == location.module {
					relative = "."
				}
				if _, _, err := model.layout.locate(filepath.FromSlash(relative)); err != nil {
					return nil, err
				}
				roots = append(roots, filepath.Join(filepath.FromSlash(relative), file.Filename))
			}
		}
		metadata, err := interfaceSource(location, files, interfaces, compiler)
		if err != nil {
			return nil, err
		}
		if isAttribute {
			for i, file := range files {
				if file.Filename != "model/types_gen.go" {
					continue
				}
				want, err := format.Source([]byte(file.Source))
				if err != nil {
					return nil, err
				}
				current, err := os.ReadFile(filepath.Join(location.OutputDir, file.Filename))
				if err != nil || !bytes.Equal(bytes.ReplaceAll(current, []byte("\r\n"), []byte("\n")), want) {
					return nil, fmt.Errorf("missing or stale attribute tree for %s: run its tree generator first", location.ImportPath)
				}
				files = append(files[:i], files[i+1:]...)
				break
			}
		}
		return append(files, metadata), nil
	}
	if err := os.MkdirAll(location.OutputDir, 0755); err != nil {
		return err
	}
	if err := update(location.OutputDir, location.Package, render); err != nil {
		return fmt.Errorf("generate %s: %w", location.ImportPath, err)
	}
	return updatePassRoots(location.root, roots)
}
