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
					field.sort, field.list, field.optional = f.Sort, f.List, f.Optional
					field.typ = f.Type("")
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
				field := attrField{name: f.name, list: f.list, optional: f.optional, span: f.span}
				if f.typ != nil {
					field.typ, field.value = r.typeName(f.typ), f.typ
				} else {
					field.sort, field.typ = f.sort.name, f.sortType()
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
