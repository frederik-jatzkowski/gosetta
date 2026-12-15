//go:build gosetta

package ir

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Stage returns the independent target IR stage.
func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "ir", Package: "ir", Builder: Spec(), LeanEnums: true}
}
