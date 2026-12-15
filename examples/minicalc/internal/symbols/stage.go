//go:build gosetta

package symbols

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Stage returns the symbols stage.
func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "symbols", Package: "symbols", DependsOn: []string{"syntax"}, Builder: Spec()}
}
