//go:build gosetta

package tooling

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// NewComposer creates a MiniCalc composer rooted at the Go module.
func NewComposer() *gosetta.Composer {
	return gosetta.NewComposerFactory().Composer(".", "examples/minicalc/internal")
}
