//go:build gosetta

package gosetta

import (
	"fmt"
	"go/token"
	"reflect"
	"strings"
)

type IRSortRef struct{ name string }

type IRSpec struct {
	specSource
	root IRSortRef
	defs []*irDefinition
}
type irDefinition struct {
	name     string
	enum     bool
	variants []*irPayload
}
type irPayload struct {
	name   string
	fields []irField
}
type irField struct {
	name string
	typ  reflect.Type
	sort IRSortRef
	list bool
	span bool

	optional bool
}
type irFactory struct{ compiler compilerBinding }

// Factory creates a factory for target IR schemas.
func (IRFactories) Factory(compiler compilerBinding) irFactory { return irFactory{compiler: compiler} }

func (irFactory) Sort(name string) IRSortRef { return IRSortRef{name} }

func (f irFactory) Spec(root IRSortRef, definitions ...*irDefinition) *IRSpec {
	return &IRSpec{specSource: captureSpecSource().withCompiler(f.compiler), root: root, defs: definitions}
}

func (irFactory) Record(sort IRSortRef, fields ...irField) *irDefinition {
	payload := &irPayload{name: sort.name, fields: fields}
	return &irDefinition{name: sort.name, variants: []*irPayload{payload}}
}

func (irFactory) Enum(sort IRSortRef, variants ...*irPayload) *irDefinition {
	return &irDefinition{name: sort.name, enum: true, variants: variants}
}

func (irFactory) Variant(name string, fields ...irField) *irPayload {
	return &irPayload{name: name, fields: fields}
}

func (irFactory) Field[T any](name string) irField {
	return irField{name: name, typ: reflect.TypeFor[T]()}
}

// Span declares the field Span with the node's optional source range.
func (f irFactory) Span() irField {
	return irField{name: "Span", typ: configOf(f.compiler).SpanOption, span: true}
}

func (irFactory) SortField(name string, sort IRSortRef) irField {
	return irField{name: name, sort: sort}
}

func (irFactory) ListField(name string, sort IRSortRef) irField {
	return irField{name: name, sort: sort, list: true}
}

// OptionalField declares a child that may be absent as a lean.Option.
func (irFactory) OptionalField(name string, sort IRSortRef) irField {
	return irField{name: name, sort: sort, optional: true}
}

// sortType renders the Go type of a child field.
func (f irField) sortType() string {
	switch {
	case f.list:
		return listShape(f.sort.name).value
	case f.optional:
		return optionShape(f.sort.name).value
	default:
		return f.sort.name
	}
}

func (s *IRSpec) validate() error {
	names := map[string]bool{}
	register := func(name string) error {
		if !token.IsIdentifier(name) || !token.IsExported(name) || names[name] {
			return fmt.Errorf("invalid or duplicate IR declaration %q", name)
		}
		names[name] = true
		return nil
	}
	sorts := map[string]*irDefinition{}
	for _, d := range s.defs {
		if err := register(d.name); err != nil {
			return err
		}
		sorts[d.name] = d
		if len(d.variants) == 0 {
			return fmt.Errorf("empty IR enum %s", d.name)
		}
		for _, p := range d.variants {
			if d.enum {
				for _, name := range []string{p.name, "New" + d.name + p.name} {
					if err := register(name); err != nil {
						return err
					}
				}
			}
			if err := register("Make" + p.name); err != nil {
				return err
			}
			fields := map[string]bool{}
			for _, f := range p.fields {
				if !token.IsIdentifier(f.name) || !token.IsExported(f.name) || fields[f.name] {
					return fmt.Errorf("invalid or duplicate IR field %s.%s", p.name, f.name)
				}
				fields[f.name] = true
				if f.span {
					if f.typ == nil {
						return fmt.Errorf("%s: a source span requires compiler types", p.name)
					}
					continue
				}
				if f.name == "Span" {
					return fmt.Errorf("%s: field name Span is reserved for the source span, declare it with Span()", p.name)
				}
				if f.typ != nil {
					typ := f.typ
					if item, ok := listElement(typ); ok {
						typ = item
					}
					if err := validateAttributeType(typ); err != nil {
						return fmt.Errorf("%s.%s: %w", p.name, f.name, err)
					}
				}
			}
			for _, f := range p.fields {
				if fields["Use"+f.name] {
					return fmt.Errorf("IR field collides with accessor %s.Use%s", p.name, f.name)
				}
			}
		}
	}
	if sorts[s.root.name] == nil {
		return fmt.Errorf("undefined IR root %q", s.root.name)
	}
	for _, d := range s.defs {
		for _, p := range d.variants {
			for _, f := range p.fields {
				if f.typ == nil && sorts[f.sort.name] == nil {
					return fmt.Errorf("%s.%s: undefined IR sort %q", p.name, f.name, f.sort.name)
				}
			}
		}
	}
	// The zero value of an enum is its first variant. Lists and optional
	// fields are empty by default, so they end the recursion.
	if name := irCycle(s.defs, func(d *irDefinition, p *irPayload, f irField) bool {
		return p == d.variants[0] && !f.list && !f.optional
	}); name != "" {
		return fmt.Errorf("non-finite IR zero value at %s", name)
	}
	// Go stores the value of an option inline, so a struct cannot contain itself
	// through one. Lists and enums refer to their values.
	if name := irCycle(s.defs, func(d *irDefinition, _ *irPayload, f irField) bool {
		return !d.enum && !f.list
	}); name != "" {
		return fmt.Errorf("IR record %s contains itself through optional fields, use an enum or a list", name)
	}
	return nil
}

// irCycle returns a sort that contains itself through the selected child fields.
func irCycle(defs []*irDefinition, follow func(*irDefinition, *irPayload, irField) bool) string {
	sorts := map[string]*irDefinition{}
	for _, d := range defs {
		sorts[d.name] = d
	}
	active, done := map[string]bool{}, map[string]bool{}
	var visit func(*irDefinition) string
	visit = func(d *irDefinition) string {
		if active[d.name] {
			return d.name
		}
		if done[d.name] {
			return ""
		}
		active[d.name] = true
		for _, p := range d.variants {
			for _, f := range p.fields {
				if f.typ != nil || !follow(d, p, f) {
					continue
				}
				if name := visit(sorts[f.sort.name]); name != "" {
					return name
				}
			}
		}
		delete(active, d.name)
		done[d.name] = true
		return ""
	}
	for _, d := range defs {
		if name := visit(d); name != "" {
			return name
		}
	}
	return ""
}

func (s *IRSpec) render(ctx stageContext) ([]SourceFile, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	r := attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean"}}
	var b strings.Builder
	for _, d := range s.defs {
		if !d.enum {
			continue
		}
		variants := make([]string, len(d.variants))
		for i, p := range d.variants {
			variants[i] = p.name
		}
		variants[0] += " default"
		fmt.Fprintf(&b, "//golean:generate:enum %s { %s }\n", d.name, strings.Join(variants, ", "))
	}
	fmt.Fprintf(&b, "package %s\n", ctx.Package)
	for _, d := range s.defs {
		for _, p := range d.variants {
			fmt.Fprintf(&b, "type %s struct {\n", p.name)
			types := make([]string, len(p.fields))
			for i, f := range p.fields {
				typ := f.sortType()
				if f.typ != nil {
					typ = r.typeName(f.typ)
				}
				types[i] = typ
				fmt.Fprintf(&b, "%s %s\n", f.name, typ)
			}
			b.WriteString("}\n")
			args, fields := []string{}, []string{}
			for i, f := range p.fields {
				fmt.Fprintf(&b, "//golean:export\nfunc (node %s) Use%s() %s {return node.%s}\n", p.name, f.name, types[i], f.name)
				args = append(args, fmt.Sprintf("arg%d %s", i, types[i]))
				fields = append(fields, fmt.Sprintf("%s:arg%d", f.name, i))
			}
			value := p.name + "{" + strings.Join(fields, ",") + "}"
			if d.enum {
				value = "New" + d.name + p.name + "(" + value + ")"
			}
			fmt.Fprintf(&b, "//golean:export\nfunc Make%s(%s) %s { return %s }\n", p.name, strings.Join(args, ","), d.name, value)
		}
	}
	files := r.file(b.String())
	files[0].Filename = "ir_gen.go"
	return files, nil
}

// Generate writes the artifacts owned by this spec.
func (s *IRSpec) Generate() error { return generateOwned(s) }
