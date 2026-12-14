// Package gosetta defines the public API for compiler stage specifications.
package gosetta

// SourceFile is one Go source file emitted by a stage specification.
type SourceFile struct {
	Filename string
	Source   string
}
