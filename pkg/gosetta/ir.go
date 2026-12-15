package gosetta

import (
	"fmt"
	"go/token"
	"reflect"
	"strings"
)

// IRSort identifies a sort within a target schema.
func IRSort(name string) IRSortRef { return IRSortRef{name} }

type IRSortRef struct{ name string }

type IRSpec struct {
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
}
type IRRecordBuilder struct {
	spec    *IRSpec
	payload *irPayload
}
type IREnumBuilder struct {
	spec *IRSpec
	def  *irDefinition
}
type IRVariantBuilder struct {
	enum    *IREnumBuilder
	payload *irPayload
}

func NewIRSpec() *IRSpec                      { return &IRSpec{} }
func (s *IRSpec) Root(root IRSortRef) *IRSpec { s.root = root; return s }
func (s *IRSpec) Record(sort IRSortRef) *IRRecordBuilder {
	p := &irPayload{name: sort.name}
	s.defs = append(s.defs, &irDefinition{name: sort.name, variants: []*irPayload{p}})
	return &IRRecordBuilder{s, p}
}
func (s *IRSpec) Enum(sort IRSortRef) *IREnumBuilder {
	d := &irDefinition{name: sort.name, enum: true}
	s.defs = append(s.defs, d)
	return &IREnumBuilder{s, d}
}
func (b *IREnumBuilder) Variant(name string) *IRVariantBuilder {
	p := &irPayload{name: name}
	b.def.variants = append(b.def.variants, p)
	return &IRVariantBuilder{b, p}
}
func (b *IREnumBuilder) EndEnum() *IRSpec              { return b.spec }
func (b *IRRecordBuilder) EndRecord() *IRSpec          { return b.spec }
func (b *IRVariantBuilder) EndVariant() *IREnumBuilder { return b.enum }
func (b *IRRecordBuilder) Field[T any](name string) *IRRecordBuilder {
	b.payload.fields = append(b.payload.fields, irField{name: name, typ: reflect.TypeFor[T]()})
	return b
}
func (b *IRVariantBuilder) Field[T any](name string) *IRVariantBuilder {
	b.payload.fields = append(b.payload.fields, irField{name: name, typ: reflect.TypeFor[T]()})
	return b
}
func (b *IRRecordBuilder) SortField(name string, sort IRSortRef) *IRRecordBuilder {
	b.payload.fields = append(b.payload.fields, irField{name: name, sort: sort})
	return b
}
func (b *IRVariantBuilder) SortField(name string, sort IRSortRef) *IRVariantBuilder {
	b.payload.fields = append(b.payload.fields, irField{name: name, sort: sort})
	return b
}
func (b *IRRecordBuilder) ListField(name string, sort IRSortRef) *IRRecordBuilder {
	b.payload.fields = append(b.payload.fields, irField{name: name, sort: sort, list: true})
	return b
}
func (b *IRVariantBuilder) ListField(name string, sort IRSortRef) *IRVariantBuilder {
	b.payload.fields = append(b.payload.fields, irField{name: name, sort: sort, list: true})
	return b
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
				if f.typ != nil {
					if err := validateAttributeType(f.typ); err != nil {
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
	for _, defaults := range []bool{false, true} {
		active, done := map[string]bool{}, map[string]bool{}
		var visit func(string) error
		visit = func(name string) error {
			if active[name] {
				if defaults {
					return fmt.Errorf("non-finite IR zero value at %s", name)
				}
				return fmt.Errorf("mutually recursive IR sort %s", name)
			}
			if done[name] {
				return nil
			}
			active[name] = true
			for _, p := range sorts[name].variants {
				for _, f := range p.fields {
					if f.typ != nil || defaults && f.list || !defaults && f.sort.name == name {
						continue
					}
					if err := visit(f.sort.name); err != nil {
						return err
					}
				}
				if defaults {
					break
				}
			}
			delete(active, name)
			done[name] = true
			return nil
		}
		for _, d := range s.defs {
			if err := visit(d.name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *IRSpec) Generate(ctx StageContext) ([]SourceFile, error) {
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
				typ := f.sort.name
				if f.typ != nil {
					typ = r.typeName(f.typ)
				} else if f.list {
					typ = "lean.List[" + typ + "]"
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
