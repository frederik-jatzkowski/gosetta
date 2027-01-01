package generator

import (
	"go/constant"
	"go/token"
	"go/types"
	"iter"
	"reflect"
	"strings"
)

// Types interns the types that specs refer to. Packages are checked again when
// a stage adds files to them, which gives the same type a new identity in
// go/types. Interned types are equal if they have the same import path and name.
type Types struct {
	byName map[string]*Type

	// MethodConstant evaluates a method that returns a constant.
	MethodConstant func(receiver *Type, method string) (constant.Value, error)
}

func NewTypes() *Types { return &Types{byName: map[string]*Type{}} }

// Of returns the interned type. The latest version of a type wins, since an
// earlier one may refer to declarations that were still missing.
func (u *Types) Of(typ types.Type) *Type {
	if typ == nil {
		return nil
	}
	typ = types.Unalias(typ)
	name := typeKey(typ)
	if known := u.byName[name]; known != nil {
		known.typ = typ
		return known
	}
	result := &Type{typ: typ, universe: u}
	u.byName[name] = result
	return result
}

// list returns lean.List[item], given another instance of a go-lean type.
func (u *Types) list(sibling, item *Type) *Type {
	named := sibling.named()
	if named == nil || named.Obj().Pkg() == nil {
		return nil
	}
	list, ok := named.Obj().Pkg().Scope().Lookup("List").(*types.TypeName)
	if !ok {
		return nil
	}
	typ, err := types.Instantiate(nil, list.Type(), []types.Type{item.typ}, false)
	if err != nil {
		return nil
	}
	return u.Of(typ)
}

// typeKey names a type with full import paths.
func typeKey(typ types.Type) string {
	switch typ := types.Unalias(typ).(type) {
	case *types.Basic:
		return basicName(typ)
	case *types.Named:
		name := typ.Obj().Name()
		if pkg := typ.Obj().Pkg(); pkg != nil {
			name = pkg.Path() + "." + name
		}
		return name + typeArguments(typ)
	case *types.Pointer:
		return "*" + typeKey(typ.Elem())
	case *types.Slice:
		return "[]" + typeKey(typ.Elem())
	default:
		return types.TypeString(typ, nil)
	}
}

// basicName resolves byte and rune.
func basicName(typ *types.Basic) string {
	if typ.Kind() < types.UntypedBool && typ.Kind() != types.Invalid && typ.Kind() != types.UnsafePointer {
		return types.Typ[typ.Kind()].Name()
	}
	return typ.Name()
}

func typeArguments(typ *types.Named) string {
	if typ.TypeArgs().Len() == 0 {
		return ""
	}
	var args []string
	for arg := range typ.TypeArgs().Types() {
		args = append(args, typeKey(arg))
	}
	return "[" + strings.Join(args, ",") + "]"
}

// Type describes a Go type that a spec refers to. Its methods follow
// reflect.Type.
type Type struct {
	typ      types.Type
	universe *Types
}

func (t *Type) named() *types.Named {
	named, _ := t.typ.(*types.Named)
	return named
}

// PkgPath is empty for predeclared and unnamed types.
func (t *Type) PkgPath() string {
	if named := t.named(); named != nil && named.Obj().Pkg() != nil {
		return named.Obj().Pkg().Path()
	}
	return ""
}

func (t *Type) packageName() string {
	if named := t.named(); named != nil && named.Obj().Pkg() != nil {
		return named.Obj().Pkg().Name()
	}
	return ""
}

func (t *Type) Name() string {
	switch typ := t.typ.(type) {
	case *types.Basic:
		return basicName(typ)
	case *types.Named:
		return typ.Obj().Name() + typeArguments(typ)
	}
	return ""
}

func (t *Type) String() string {
	if pkg := t.packageName(); pkg != "" {
		return pkg + "." + t.Name()
	}
	if name := t.Name(); name != "" {
		return name
	}
	return types.TypeString(t.typ, (*types.Package).Name)
}

func (t *Type) Kind() reflect.Kind {
	switch typ := t.typ.Underlying().(type) {
	case *types.Basic:
		switch typ.Kind() {
		case types.Bool:
			return reflect.Bool
		case types.String:
			return reflect.String
		case types.Int:
			return reflect.Int
		case types.Int8:
			return reflect.Int8
		case types.Int16:
			return reflect.Int16
		case types.Int32:
			return reflect.Int32
		case types.Int64:
			return reflect.Int64
		case types.Uint:
			return reflect.Uint
		case types.Uint8:
			return reflect.Uint8
		case types.Uint16:
			return reflect.Uint16
		case types.Uint32:
			return reflect.Uint32
		case types.Uint64:
			return reflect.Uint64
		case types.Uintptr:
			return reflect.Uintptr
		case types.Float32:
			return reflect.Float32
		case types.Float64:
			return reflect.Float64
		}
	case *types.Struct:
		return reflect.Struct
	case *types.Signature:
		return reflect.Func
	case *types.Interface:
		return reflect.Interface
	case *types.Pointer:
		return reflect.Pointer
	case *types.Slice:
		return reflect.Slice
	case *types.Array:
		return reflect.Array
	case *types.Map:
		return reflect.Map
	case *types.Chan:
		return reflect.Chan
	}
	return reflect.Invalid
}

func (t *Type) isAny() bool {
	typ, ok := t.typ.Underlying().(*types.Interface)
	return ok && typ.Empty()
}

// is reports whether t is the predeclared type with this name.
func (t *Type) is(name string) bool { return t.PkgPath() == "" && t.Name() == name }

// arguments returns the type arguments of an instance of a go-lean type.
func (t *Type) arguments(name string) []*Type {
	named := t.named()
	if named == nil || t.PkgPath() != leanImport || named.Obj().Name() != name {
		return nil
	}
	return t.typeArguments()
}

// typeArguments returns the type arguments of an instance of any generic type.
func (t *Type) typeArguments() []*Type {
	var args []*Type
	if named := t.named(); named != nil {
		for arg := range named.TypeArgs().Types() {
			args = append(args, t.universe.Of(arg))
		}
	}
	return args
}

// Field is a field that a struct declares itself.
type Field struct {
	Name      string
	Type      *Type
	Anonymous bool
}

func (f Field) IsExported() bool { return token.IsExported(f.Name) }

func (t *Type) structure() *types.Struct {
	structure, _ := t.typ.Underlying().(*types.Struct)
	return structure
}

func (t *Type) NumField() int {
	if s := t.structure(); s != nil {
		return s.NumFields()
	}
	return 0
}

func (t *Type) Field(i int) Field {
	field := t.structure().Field(i)
	return Field{Name: field.Name(), Type: t.universe.Of(field.Type()), Anonymous: field.Embedded()}
}

func (t *Type) Fields() iter.Seq[Field] {
	return func(yield func(Field) bool) {
		for i := range t.NumField() {
			if !yield(t.Field(i)) {
				return
			}
		}
	}
}

func (t *Type) FieldByName(name string) (Field, bool) {
	for field := range t.Fields() {
		if field.Name == name {
			return field, true
		}
	}
	return Field{}, false
}

func (t *Type) signature() *types.Signature { return t.typ.Underlying().(*types.Signature) }

func (t *Type) NumIn() int       { return t.signature().Params().Len() }
func (t *Type) NumOut() int      { return t.signature().Results().Len() }
func (t *Type) In(i int) *Type   { return t.universe.Of(t.signature().Params().At(i).Type()) }
func (t *Type) Out(i int) *Type  { return t.universe.Of(t.signature().Results().At(i).Type()) }
func (t *Type) IsVariadic() bool { return t.signature().Variadic() }

// Func refers to a package function or, with a receiver, to a method expression.
type Func struct {
	Package     string
	PackageName string
	Receiver    *Type
	Name        string
	Type        *Type
}

// qualifiedName joins the import path, receiver and name.
func (f *Func) qualifiedName() string {
	if f.Receiver != nil {
		return f.Package + "." + f.Receiver.Name() + "." + f.Name
	}
	return f.Package + "." + f.Name
}

// Constant is a constant that a spec passes to a factory.
type Constant struct {
	Value constant.Value
	Type  *Type
}
