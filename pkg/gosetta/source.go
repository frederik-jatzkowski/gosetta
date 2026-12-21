//go:build gosetta

// Package gosetta defines the public API for compiler stage specifications.
package gosetta

import "github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"

// SourceFile is one Go source file emitted by a stage specification.
type SourceFile = gowriter.SourceFile
