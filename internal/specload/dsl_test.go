package specload

import (
	"go/types"
	"reflect"
	"testing"
)

// Every function of the eDSL needs a counterpart in the generator, which takes
// the type arguments as additional first parameters.
func TestGeneratorImplementsDSL(t *testing.T) {
	l, err := newLoader("../..")
	if err != nil {
		t.Fatal(err)
	}
	dsl, err := l.Import(dslPath)
	if err != nil {
		t.Fatal(err)
	}
	type pair struct {
		name     string
		public   *types.Signature
		internal reflect.Type
	}
	var pending []pair
	for _, name := range dsl.Scope().Names() {
		if fn, ok := dsl.Scope().Lookup(name).(*types.Func); ok && fn.Exported() {
			internal, ok := roots[name]
			if !ok {
				t.Errorf("%s has no counterpart", name)
				continue
			}
			pending = append(pending, pair{name, fn.Signature(), internal.Type()})
		}
	}
	if len(pending) != len(roots) {
		t.Errorf("got %d functions, want %d", len(pending), len(roots))
	}
	checked := map[string]bool{}
	for len(pending) != 0 {
		next := pending[0]
		pending = pending[1:]
		want := next.public.TypeParams().Len() + next.public.Params().Len()
		if next.internal.NumIn() != want || next.internal.IsVariadic() != next.public.Variadic() || next.internal.NumOut() != 1 {
			t.Errorf("%s: counterpart is %s, want %d parameters", next.name, next.internal, want)
			continue
		}
		result := next.public.Results().At(0).Type()
		named, ok := types.Unalias(result).(*types.Named)
		if pointer, isPointer := types.Unalias(result).(*types.Pointer); isPointer {
			named, ok = types.Unalias(pointer.Elem()).(*types.Named)
		}
		if !ok || named.Obj().Pkg() != dsl || checked[named.Obj().Name()] {
			continue
		}
		checked[named.Obj().Name()] = true
		for selection := range types.NewMethodSet(types.NewPointer(named)).Methods() {
			method := selection.Obj().(*types.Func)
			if !method.Exported() {
				continue
			}
			name := named.Obj().Name() + "." + method.Name()
			internal, ok := next.internal.Out(0).MethodByName(method.Name())
			if !ok {
				t.Errorf("%s has no counterpart in %s", name, next.internal.Out(0))
				continue
			}
			pending = append(pending, pair{name, method.Signature(), reflect.Zero(next.internal.Out(0)).Method(internal.Index).Type()})
		}
	}
	if len(checked) < 30 {
		t.Errorf("only found %d types", len(checked))
	}
}
