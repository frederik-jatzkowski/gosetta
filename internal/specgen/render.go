// Package specgen provides the render boundary for generator fixtures.
package specgen

import (
	"reflect"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
)

type Compiler struct {
	Settings, Diagnostic, Span, SpanOption, Diagnostics reflect.Type
	ConstructorPackage, ConstructorName                 string
	Module                                              string
	Err                                                 error
}

type StageLocation struct {
	Package    string
	OutputDir  string
	ImportPath string
}

type Context struct {
	StageLocation
	Dependencies map[string]StageLocation
	Compiler     Compiler
}

// Render is installed by gosetta so cross-package generator fixtures can
// exercise rendering against synthetic locations without writing artifacts.
var Render func(spec any, context Context) ([]gowriter.SourceFile, error)
