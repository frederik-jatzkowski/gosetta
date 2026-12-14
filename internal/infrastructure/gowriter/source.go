package gowriter

// SourceFile is one Go source file emitted by a stage.
type SourceFile struct {
	Filename string
	Source   string
}
