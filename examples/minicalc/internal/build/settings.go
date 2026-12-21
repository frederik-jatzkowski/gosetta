package build

// Settings contains the compiler-wide build configuration.
type Settings struct {
	OptimizationLevel uint
}

// ShouldEliminateDeadCode reports whether to run dead-code elimination.
//
//golean:export
func (s Settings) ShouldEliminateDeadCode() bool {
	return s.OptimizationLevel >= 2
}

// DefaultSettings returns the default compiler settings.
//
//golean:export
func DefaultSettings() Settings { return Settings{OptimizationLevel: 2} }
