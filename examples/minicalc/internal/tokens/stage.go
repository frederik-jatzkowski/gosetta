//go:build gosetta

package tokens

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Stage returns the MiniCalc lexer stage.
func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "tokens", Package: "tokens", Builder: Spec()}
}
