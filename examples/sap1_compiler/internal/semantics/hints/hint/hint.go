// Package hint represents an expression's result type before looking up bindings.
package hint

import "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"

type Hint struct {
	Type        typedir.Type
	FromBinding bool
	BindingID   uint32
}
