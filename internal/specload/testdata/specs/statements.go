//go:build gosetta

package specs

import (
	"strings"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// want "specs are read, not run: \"for\" is not supported"
func Loop() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	for range 2 {
	}
	return f.Spec(root, f.Record(root))
}

// want "specs are read, not run: \"if\" is not supported"
func Condition() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	if root == f.Sort("Other") {
		return nil
	}
	return f.Spec(root, f.Record(root))
}

// want "specs are read, not run: this assignment with \"=\" is not supported"
func Assignment() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	root = f.Sort("Other")
	return f.Spec(root, f.Record(root))
}

// want "specs are read, not run: a declaration is not supported"
func Declaration() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	var _ = root
	return f.Spec(root, f.Record(root))
}

// want "specs are read, not run: the operator \"&\" is not supported"
func Literal() *gosetta.IRSpec {
	return &gosetta.IRSpec{}
}

// want "specs are read, not run: a composite literal is not supported"
func CompositeLiteral() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	return f.Spec(gosetta.IRSortRef{})
}

// want "specs are read, not run: this call is not supported"
func OutsideCall() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort(strings.ToUpper("Program"))
	return f.Spec(root, f.Record(root))
}

// want "Recursive calls itself"
func Recursive() *gosetta.IRSpec {
	return Recursive()
}

// want "undefined: missing"
func TypeError() *gosetta.IRSpec {
	return missing
}

// want "specs are read, not run: this call is not supported"
func CallWithArguments() *gosetta.IRSpec {
	return named("Program")
}

func named(name string) *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort(name)
	return f.Spec(root, f.Record(root))
}

const program = "Pro" + "gram"

func ConstantName() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := (f.Sort(program))
	return f.Spec(root, f.Record(root))
}
