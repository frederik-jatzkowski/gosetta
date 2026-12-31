//go:build gosetta

// Package compiler passes two indexes to a validation and a transform.
package compiler

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/facts"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/rewrite"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		parser.Spec(), analysis.Spec(), resolved.Spec(), facts.Spec(), lengths.Spec(), first.Spec(), rewrite.Spec(),
	)
}
