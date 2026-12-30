//go:build gosetta

package gosetta

import "fmt"

const diagnosticHelper = `
func failureDiagnostics(stage string, code string, message string) gosetta.Diagnostics {
    return lean.Cons(gosetta.NewDiagnostic(stage, code, message, lean.None[gosetta.SourceSpan]()), gosetta.Diagnostics{})
}
`

func leanDiagnosticsType() string { return leanGoName(diagnosticsImport, "Diagnostics") }

// leanDiagnosticsAt names the constructor of one diagnostic with a span.
func leanDiagnosticsAt() string     { return leanGoName(diagnosticsImport, "DiagnosticAt") }
func leanSourceSpan() string        { return leanGoName(diagnosticsImport, "SourceSpan") }
func leanDiagnosticsSingle() string { return leanGoName(diagnosticsImport, "SingleDiagnostic") }

const leanDiagnosticsModule = "pkg.gosetta.gosetta"

func (p *SyntaxSpec) treeSchema(r *attrRender) (string, []attrSort, error) {
	grammar, err := p.compileGrammar()
	if err != nil {
		return "", nil, err
	}
	var sorts []attrSort
	for _, sort := range grammar.Sorts {
		out := attrSort{name: sort.Name, enum: true}
		for _, prod := range grammar.Statements {
			if prod.Left != sort.Name {
				continue
			}
			variant := attrVariant{name: prod.Variant}
			for _, f := range prod.Fields {
				field := attrField{name: f.Name, typ: f.ValueType}
				if f.TokenField == "" {
					field.sort = prod.Right[f.Position]
					field.typ = field.sort
				}
				variant.fields = append(variant.fields, field)
			}
			variant.fields = append(variant.fields, attrField{name: "Span", typ: r.spanType(), span: true, value: r.ctx.Compiler.SpanOption})
			out.variants = append(out.variants, variant)
		}
		sorts = append(sorts, out)
	}
	return grammar.Start, sorts, nil
}

func (p *IRSpec) treeSchema(r *attrRender) (string, []attrSort, error) {
	if err := p.validate(); err != nil {
		return "", nil, err
	}
	var sorts []attrSort
	for _, def := range p.defs {
		out := attrSort{name: def.name, enum: def.enum}
		for _, payload := range def.variants {
			variant := attrVariant{name: payload.name}
			for _, f := range payload.fields {
				field := attrField{name: f.name, list: f.list, span: f.span}
				if f.typ != nil {
					field.typ, field.value = r.typeName(f.typ), f.typ
				} else {
					field.sort, field.typ = f.sort.name, f.sort.name
					if f.list {
						field.typ = listShape(field.typ).value
					}
				}
				variant.fields = append(variant.fields, field)
			}
			out.variants = append(out.variants, variant)
		}
		sorts = append(sorts, out)
	}
	return p.root.name, sorts, nil
}

func (p *AttrSpec) treeSchema(r *attrRender) (string, []attrSort, error) {
	return p.tree.treeSchema(r)
}

// Direct enum recursion is modeled structurally. Recursion through a list
// step or a different sort would create a mutually recursive Go call graph.
func validateTreeWalk(sorts []attrSort) error {
	byName := map[string]attrSort{}
	for _, sort := range sorts {
		byName[sort.name] = sort
	}
	active, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		if active[name] {
			return fmt.Errorf("tree traversal requires unsupported mutual recursion through sort %s", name)
		}
		if done[name] {
			return nil
		}
		active[name] = true
		for _, variant := range byName[name].variants {
			for _, field := range variant.fields {
				if field.sort == name && field.list {
					return fmt.Errorf("%s.%s requires an unsupported recursive list walk", variant.name, field.name)
				}
				if field.sort != "" && field.sort != name {
					if err := visit(field.sort); err != nil {
						return err
					}
				}
			}
		}
		delete(active, name)
		done[name] = true
		return nil
	}
	for _, sort := range sorts {
		if err := visit(sort.name); err != nil {
			return err
		}
	}
	return validateTreeNames(sorts)
}

func validateTreeNames(sorts []attrSort) error {
	for _, sort := range sorts {
		if sort.name == "CompileError" {
			return fmt.Errorf("tree sort %s collides with the pass error type", sort.name)
		}
		for _, v := range sort.variants {
			if v.name == "CompileError" {
				return fmt.Errorf("tree variant %s collides with the pass error type", v.name)
			}
		}
	}
	return nil
}
