package generator

import (
	"go/types"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
)

// SourceFile is one file that a stage generates.
type SourceFile = gowriter.SourceFile

// Compiler holds the types that all stages of a compiler share.
type Compiler struct {
	Settings, Diagnostic, Span, SpanOption, Diagnostics *Type
	ConstructorPackage, ConstructorName                 string
	Module                                              string
	Err                                                 error
}

// StageLocation locates the package of a stage.
type StageLocation struct {
	Package    string
	OutputDir  string
	ImportPath string
}

// Context is what a stage needs to know about its surroundings.
type Context struct {
	StageLocation
	Dependencies map[string]StageLocation
	Compiler     Compiler
	Host         Host
}

// Host gives access to the packages of a run, including generated ones.
type Host interface {
	Import(path string) (*types.Package, error)
}

type stageContext = Context
type stageLocation = StageLocation
