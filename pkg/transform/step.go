package transform

// Step is the value and rewrite status from one tree traversal.
type Step[T any] struct {
	Value   T
	Changed bool
}
