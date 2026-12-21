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
	resolver, output, err := resolvePipeline(location, settings, model.ctx.Compiler.Diagnostic, steps)
	if err != nil {
		return nil, err
	}
	files := renderGoPipeline(model.ctx, settings, resolver, output)
	lean, err := renderLeanPipeline(*model, settings, resolver, output)
	if err != nil {
		return nil, err
	}
	return append(files, lean), nil
}

func resolvePipeline(location specLocation, settings, diagnostic reflect.Type, steps []pipelineStep) (*pipelineResolver, pipelineValue, error) {
	owners, err := pipelineOwners(steps, settings, diagnostic)
	if err != nil {
		return nil, pipelineValue{}, err
	}
	for _, owner := range owners {
		if owner.ImportPath == location.ImportPath {
			return nil, pipelineValue{}, fmt.Errorf("pipeline %s depends on itself", owner.ImportPath)
		}
	}
	loader, err := loadPipelinePackages(location.root, owners)
	if err != nil {
		return nil, pipelineValue{}, err
	}
	resolver := &pipelineResolver{settings: settings, diagnostic: diagnostic, loader: loader}
	output, _, err := resolver.resolve(steps, pipelineValue{}, nil)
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
	settingsType := "gosetta.Settings"
	if settings.PkgPath() != ctx.Compiler.Diagnostic.PkgPath() {
		settingsType = render.typeName(settings)
	}
	fmt.Fprintf(&body, "func Run(settings %s, input %s) lean.Result[%s, gosetta.Diagnostics] {\n",
		settingsType, typeName(resolver.input.typ), outputType)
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
		used := output.goRef == call.primary.goRef
		for _, later := range resolver.calls[i+1:] {
			for _, input := range later.inputs {
				used = used || input.goRef == call.primary.goRef || input.goRef == call.side.goRef
			}
		}
		if !used {
			fmt.Fprintf(&body, "_ = %s\n", name)
		}
	}
	fmt.Fprintf(&body, "return lean.Ok[%s, gosetta.Diagnostics](%s)\n}\n", outputType, output.goRef)
	return render.file(body.String())
}

type pipelineContract struct {
	owner specLocation
	child *specLocation
	call  pipelineCall
}

func pipelineContracts(resolver *pipelineResolver) ([]pipelineContract, error) {
	var contracts []pipelineContract
	for _, call := range resolver.calls {
		switch step := call.step.(type) {
		case *ParserSpec, *DefSpec, *GraphAnalysisSpec:
			contracts = append(contracts, pipelineContract{owner: call.owner, call: call})
		case pipelineDescription:
			settings, children := step.pipelineDetails()
			nested, _, err := resolvePipeline(call.owner, settings, resolver.diagnostic, children)
			if err != nil {
				return nil, err
			}
			deps, err := pipelineContracts(nested)
			if err != nil {
				return nil, err
			}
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
	fmt.Fprintf(&body, "noncomputable def Run (%s : %s)%s (input : %s) : Except %s %s := do\n",
		settingsName, settingsType, leanArgs(params), leanPipelineType(resolver.input.typ), diagnostics, leanPipelineType(output.typ))
	cursor := 0
	for i, call := range resolver.calls {
		callee := "Gosetta." + leanIdent(call.owner.ImportPath) + ".Run"
		var args []string
		if call.settings {
			args = append(args, "settings")
		}
		switch step := call.step.(type) {
		case *GraphProjectionSpec:
			callee = "Gosetta." + leanIdent(call.owner.ImportPath) + ".project"
		case *ParserSpec, *DefSpec, *GraphAnalysisSpec:
			callee = arguments[cursor] + ".operation"
			cursor++
		case pipelineDescription:
			typ, children := step.pipelineDetails()
			nested, _, err := resolvePipeline(call.owner, typ, resolver.diagnostic, children)
			if err != nil {
				return SourceFile{}, err
			}
			dependencies, err := pipelineContracts(nested)
			if err != nil {
				return SourceFile{}, err
			}
			args = append(args, arguments[cursor:cursor+len(dependencies)]...)
			cursor += len(dependencies)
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
	fmt.Fprintf(&body, "  pure %s\n\nend %s\n", output.lean, model.namespace())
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
