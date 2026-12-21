//go:build gosetta

package gosetta

import (
	"fmt"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

func buildPipeline(spec interface {
	ownedSpec
	pipelineDescription
}, model *leanPassModel) ([]SourceFile, error) {
	location, err := spec.sourceLocation()
	if err != nil {
		return nil, err
	}
	settings, steps := spec.pipelineDetails()
	var optional *optionalDriver
	var input treeSpec
	var declared pipelineTree
	var extra []specLocation
	if description, ok := spec.(optionalPipelineDescription); ok {
		options := description.optionalDetails()
		input = options.input
		predicate, err := resolveOptionalPredicate(options.enabled, settings)
		if err != nil {
			return nil, err
		}
		declared, err = describePipelineTree(input)
		if err != nil {
			return nil, err
		}
		optional = &optionalDriver{predicate: predicate}
		extra = append(extra, specLocation{StageLocation: stageLocation{ImportPath: predicate.pkg}})
	}
	resolver, output, err := resolvePipeline(location, settings, model.ctx.Compiler.Diagnostic, steps, spec.isAnalysis(), extra...)
	if err != nil {
		return nil, err
	}
	if optional != nil {
		if !declared.matches(resolver.input.typ) {
			return nil, fmt.Errorf("optional pipeline starts with %s, expected %s.%s", resolver.input.typ, declared.pkg, declared.root)
		}
		pkg, err := resolver.loader.Import(optional.predicate.pkg)
		if err != nil {
			return nil, err
		}
		optional.predicate.packageName = pkg.Name()
		optional.projection, err = optionalProjection(input, declared, output.typ, steps)
		if err != nil {
			return nil, err
		}
		resolver.optional = optional
	}
	files := renderGoPipeline(model.ctx, settings, resolver, output)
	lean, err := renderLeanPipeline(*model, settings, resolver, output)
	if err != nil {
		return nil, err
	}
	return append(files, lean), nil
}

func resolvePipeline(location specLocation, settings, diagnostic reflect.Type, steps []pipelineStep, analysis bool, extra ...specLocation) (*pipelineResolver, pipelineValue, error) {
	owners, err := pipelineOwners(steps, settings, diagnostic)
	if err != nil {
		return nil, pipelineValue{}, err
	}
	for _, owner := range owners {
		if owner.ImportPath == location.ImportPath {
			return nil, pipelineValue{}, fmt.Errorf("pipeline %s depends on itself", owner.ImportPath)
		}
	}
	if analysis {
		for _, step := range steps {
			deps, err := dependenciesFor(step.(ownedSpec))
			if err != nil {
				return nil, pipelineValue{}, err
			}
			for _, dep := range deps {
				if _, executable := dep.spec.(pipelineStep); executable {
					owner, err := dep.spec.sourceLocation()
					if err != nil {
						return nil, pipelineValue{}, err
					}
					if owner.ImportPath != location.ImportPath {
						owners = append(owners, owner)
					}
				}
			}
		}
	}
	loader, err := loadPipelinePackages(location.root, append(owners, extra...))
	if err != nil {
		return nil, pipelineValue{}, err
	}
	resolver := &pipelineResolver{settings: settings, diagnostic: diagnostic, loader: loader, analysis: analysis}
	output, available, err := resolver.resolve(steps, pipelineValue{}, nil)
	if analysis && err == nil {
		resolver.results = resolver.published(available)
	}
	return resolver, output, err
}

func renderGoPipeline(ctx stageContext, settings reflect.Type, resolver *pipelineResolver, output pipelineValue) []SourceFile {
	render := attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean", diagnosticsImport: "gosetta"}}
	typeName := func(typ types.Type) string {
		return types.TypeString(typ, func(pkg *types.Package) string {
			return strings.TrimSuffix(render.qualifier(pkg.Path()), ".")
		})
	}
	var body strings.Builder
	fmt.Fprintf(&body, "package %s\n\n", ctx.Package)
	outputType := typeName(output.typ)
	if resolver.optional != nil {
		outputType = typeName(resolver.input.typ)
		if projection := resolver.optional.projection; projection != nil {
			projection.renderGo(&body, &render)
		}
	}
	if resolver.analysis {
		outputType = "Results"
		for i, input := range resolver.external {
			fmt.Fprintf(&body, "const AnalysisInput%dProducer = %q\n", i, input.producer)
		}
		for i, value := range resolver.results {
			fmt.Fprintf(&body, "const AnalysisValue%dProducer = %q\n", i, value.producer)
		}
		fmt.Fprintln(&body, "\n// Results contains the values published by the analysis.\ntype Results struct {")
		for i, value := range resolver.results {
			fmt.Fprintf(&body, "Value%d %s\n", i, typeName(value.typ))
		}
		fmt.Fprintln(&body, "}")
	}
	settingsType := "gosetta.Settings"
	if settings.PkgPath() != ctx.Compiler.Diagnostic.PkgPath() {
		settingsType = render.typeName(settings)
	}
	fmt.Fprintf(&body, "func Run(settings %s, input %s", settingsType, typeName(resolver.input.typ))
	for _, input := range resolver.external {
		fmt.Fprintf(&body, ", %s %s", input.goRef, typeName(input.typ))
	}
	fmt.Fprintf(&body, ") lean.Result[%s, gosetta.Diagnostics] {\n", outputType)
	if resolver.optional != nil {
		fmt.Fprintf(&body, "if !%s(settings) { return lean.Ok[%s, gosetta.Diagnostics](input) }\n", resolver.optional.predicate.goName(&render), outputType)
	}
	for i, call := range resolver.calls {
		var args []string
		if call.settings {
			args = append(args, "settings")
		}
		for _, input := range call.inputs {
			args = append(args, input.goRef)
		}
		name := fmt.Sprintf("value%d", i)
		operation := fmt.Sprintf("%s%s(%s)", render.qualifier(call.owner.ImportPath), call.entry, strings.Join(args, ", "))
		switch {
		case call.fallible:
			fmt.Fprintf(&body, "result%d := %s\n", i, operation)
			fmt.Fprintf(&body, "if failure := result%d.Error(); failure.IsSome() { return lean.Err[%s](failure.UnwrapOr(gosetta.Diagnostics{})) }\n", i, outputType)
			fmt.Fprintf(&body, "var zero%d %s\n%s := result%d.Value().UnwrapOr(zero%d)\n", i, typeName(call.output), name, i, i)
		case call.transform:
			fmt.Fprintf(&body, "%s := %s.Value\n", name, operation)
		default:
			fmt.Fprintf(&body, "%s := %s\n", name, operation)
		}
		isUsed := func(input pipelineValue) bool {
			return input.goRef == call.primary.goRef || input.goRef == call.side.goRef ||
				slices.ContainsFunc(call.published, func(value pipelineValue) bool { return input.goRef == value.goRef })
		}
		used := !resolver.analysis && isUsed(output) || slices.ContainsFunc(resolver.results, isUsed)
		for _, later := range resolver.calls[i+1:] {
			for _, input := range later.inputs {
				used = used || isUsed(input)
			}
		}
		if !used {
			fmt.Fprintf(&body, "_ = %s\n", name)
		}
	}
	result := output.goRef
	if resolver.optional != nil && resolver.optional.projection != nil {
		result = "projectTree" + resolver.optional.projection.to.root + "(" + result + ")"
	}
	if resolver.analysis {
		var fields []string
		for i, value := range resolver.results {
			fields = append(fields, fmt.Sprintf("Value%d: %s", i, value.goRef))
		}
		result = "Results{" + strings.Join(fields, ", ") + "}"
	}
	fmt.Fprintf(&body, "return lean.Ok[%s, gosetta.Diagnostics](%s)\n}\n", outputType, result)
	return render.file(body.String())
}

type pipelineContract struct {
	owner specLocation
	child *specLocation
	call  pipelineCall
}

func pipelineContracts(resolver *pipelineResolver) ([]pipelineContract, error) {
	var contracts []pipelineContract
	for i := range resolver.calls {
		call := &resolver.calls[i]
		switch step := call.step.(type) {
		case *ParserSpec, *DefSpec, *GraphAnalysisSpec:
			contracts = append(contracts, pipelineContract{owner: call.owner, call: *call})
		case pipelineDescription:
			settings, children := step.pipelineDetails()
			nested, _, err := resolvePipeline(call.owner, settings, resolver.diagnostic, children, step.isAnalysis())
			if err != nil {
				return nil, err
			}
			if step.isAnalysis() && (!sameAnalysisPorts(call.external, nested.external) ||
				!sameAnalysisPorts(call.published, nested.results) ||
				types.TypeString(call.inputs[0].typ, nil) != types.TypeString(nested.input.typ, nil)) {
				return nil, fmt.Errorf("%s has a stale analysis interface; regenerate the analysis before its caller", call.owner.ImportPath)
			}
			deps, err := pipelineContracts(nested)
			if err != nil {
				return nil, err
			}
			call.contracts = deps
			for _, dep := range deps {
				if dep.child == nil {
					dep.child = &call.owner
				}
				contracts = append(contracts, dep)
			}
		}
	}
	return contracts, nil
}

func sameAnalysisPorts(generated, resolved []pipelineValue) bool {
	return slices.EqualFunc(generated, resolved, func(a, b pipelineValue) bool {
		// The driver and its caller may use different Go importers.
		return a.producer == b.producer && types.TypeString(a.typ, nil) == types.TypeString(b.typ, nil)
	})
}

func contractName(owner specLocation) string {
	return leanIdent("contract:" + owner.ImportPath)
}

func renderLeanPipeline(model leanPassModel, settings reflect.Type, resolver *pipelineResolver, output pipelineValue) (SourceFile, error) {
	contracts, err := pipelineContracts(resolver)
	if err != nil {
		return SourceFile{}, err
	}
	imports := map[string]bool{leanDiagnosticsModule: true}
	if settings.PkgPath() != "" {
		imports[model.moduleName(settings.PkgPath(), reflectPackageName(settings))] = true
	}
	for _, call := range resolver.calls {
		stem := "pass_gen"
		if _, ok := call.step.(*ParserSpec); ok {
			stem = "spec_gen"
		}
		imports[model.moduleName(call.owner.ImportPath, stem)] = true
	}
	if resolver.optional != nil {
		predicate := resolver.optional.predicate
		imports[model.moduleName(predicate.pkg, predicate.packageName)] = true
		if projection := resolver.optional.projection; projection != nil {
			imports[model.moduleName(projection.from.pkg, projection.from.moduleStem)] = true
			imports[model.moduleName(projection.to.pkg, projection.to.moduleStem)] = true
		}
	}
	var modules []string
	for module := range imports {
		modules = append(modules, module)
	}
	slices.Sort(modules)
	var body strings.Builder
	fmt.Fprintln(&body, "-- Code generated by gosetta. DO NOT EDIT.")
	for _, module := range modules {
		fmt.Fprintln(&body, "import", module)
	}
	fmt.Fprintf(&body, "\nnamespace %s\n\n", model.namespace())
	diagnostics := leanGoName(diagnosticsImport, "Diagnostics")
	var params, arguments []string
	declaration := map[string]bool{}
	for _, contract := range contracts {
		name := contractName(contract.owner)
		arguments = append(arguments, fmt.Sprintf("dependency%d", len(arguments)))
		qualified := name
		if contract.child != nil {
			qualified = "Gosetta." + leanIdent(contract.child.ImportPath) + "." + name
		} else if !declaration[name] {
			declaration[name] = true
			input, output := leanPipelineType(contract.call.inputs[0].typ), leanPipelineType(contract.call.output)
			fmt.Fprintf(&body, "structure %s where\n  operation : %s → Except %s %s\n", name, input, diagnostics, output)
			switch step := contract.call.step.(type) {
			case *ParserSpec:
				fmt.Fprintf(&body, "  correct : ∀ input, Gosetta.%s.Allows (operation input)\n", leanIdent(contract.owner.ImportPath))
			case *DefSpec:
				fmt.Fprintf(&body, "  correct : ∀ input, Gosetta.%s.Allows input (input, operation input)\n", leanIdent(contract.owner.ImportPath))
			case *GraphAnalysisSpec:
				entry := leanGoName(step.entry.PkgPath(), step.entry.Name())
				fmt.Fprintf(&body, "  compute : %s → List %s\n", input, entry)
				fmt.Fprintf(&body, "  correct : ∀ input output, operation input = .ok output → Gosetta.%s.Allows compute input output\n", leanIdent(contract.owner.ImportPath))
			}
			fmt.Fprintln(&body)
		}
		params = append(params, fmt.Sprintf("(%s : %s)", arguments[len(arguments)-1], qualified))
	}
	settingsType := leanGoName(settings.PkgPath(), settings.Name())
	if settings.PkgPath() == "" {
		settingsType = leanBasicType(settings.Kind().String())
	}
	settingsName := "_settings"
	for _, call := range resolver.calls {
		if call.settings {
			settingsName = "settings"
			break
		}
	}
	outputType := leanPipelineType(output.typ)
	if resolver.optional != nil {
		settingsName = "settings"
		outputType = leanPipelineType(resolver.input.typ)
		if projection := resolver.optional.projection; projection != nil {
			projection.renderLean(&body)
		}
	}
	if resolver.analysis {
		outputType = "Results"
		fmt.Fprintln(&body, "structure Results where")
		for i, value := range resolver.results {
			fmt.Fprintf(&body, "  value%d : %s\n", i, leanPipelineType(value.typ))
		}
		fmt.Fprintln(&body)
	}
	fmt.Fprintf(&body, "noncomputable def Run (%s : %s)%s (input : %s)",
		settingsName, settingsType, leanArgs(params), leanPipelineType(resolver.input.typ))
	for _, input := range resolver.external {
		fmt.Fprintf(&body, " (%s : %s)", input.lean, leanPipelineType(input.typ))
	}
	fmt.Fprintf(&body, " : Except %s %s := do\n", diagnostics, outputType)
	if resolver.optional != nil {
		fmt.Fprintf(&body, "  if !(%s settings) then return input\n", resolver.optional.predicate.leanName())
	}
	cursor := 0
	for i, call := range resolver.calls {
		callee := "Gosetta." + leanIdent(call.owner.ImportPath) + ".Run"
		var args []string
		if call.settings {
			args = append(args, "settings")
		}
		switch call.step.(type) {
		case *GraphProjectionSpec:
			callee = "Gosetta." + leanIdent(call.owner.ImportPath) + ".project"
		case *ParserSpec, *DefSpec, *GraphAnalysisSpec:
			callee = arguments[cursor] + ".operation"
			cursor++
		case pipelineDescription:
			args = append(args, arguments[cursor:cursor+len(call.contracts)]...)
			cursor += len(call.contracts)
		}
		for _, input := range call.inputs {
			args = append(args, input.lean)
		}
		name := fmt.Sprintf("value%d", i)
		if call.fallible {
			fmt.Fprintf(&body, "  let %s ← %s %s\n", name, callee, strings.Join(args, " "))
		} else if call.transform {
			fmt.Fprintf(&body, "  let %s := (%s %s).1\n", name, callee, strings.Join(args, " "))
		} else {
			fmt.Fprintf(&body, "  let %s := %s %s\n", name, callee, strings.Join(args, " "))
		}
	}
	result := output.lean
	if resolver.optional != nil && resolver.optional.projection != nil {
		result = "(projectTree" + resolver.optional.projection.to.root + " " + result + ")"
	}
	if resolver.analysis {
		var fields []string
		for _, value := range resolver.results {
			fields = append(fields, value.lean)
		}
		result = "⟨" + strings.Join(fields, ", ") + "⟩"
	}
	fmt.Fprintf(&body, "  pure %s\n\nend %s\n", result, model.namespace())
	return SourceFile{Filename: "pass_gen.lean", Source: body.String()}, nil
}

func reflectPackageName(typ reflect.Type) string {
	name, _, _ := strings.Cut(typ.String(), ".")
	return name
}

func leanPipelineType(typ types.Type) string {
	switch typ := types.Unalias(typ).(type) {
	case *types.Named:
		name := typ.Obj()
		if name.Pkg().Path() == leanImport && name.Name() == "ByteArray" {
			return "ByteArray"
		}
		return leanGoName(name.Pkg().Path(), name.Name())
	case *types.Basic:
		return leanBasicType(typ.Name())
	default:
		return "Unit"
	}
}

func leanBasicType(name string) string {
	switch name {
	case "string":
		return "(List UInt8)"
	case "bool":
		return "Bool"
	case "uint":
		return "UInt64"
	case "int":
		return "Int64"
	default:
		return strings.ToUpper(name[:1]) + name[1:]
	}
}
