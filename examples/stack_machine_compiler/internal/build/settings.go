package build

// Settings contains the compiler-wide build configuration.
type Settings struct {
	OptimizationLevel uint
}

// MaxOptimizationIterations returns the round budget for the optimization level.
//
//golean:export
func (s Settings) MaxOptimizationIterations() uint {
	if s.OptimizationLevel == 0 {
		return 0
	}
	if s.OptimizationLevel == 1 {
		return 3
	}
	if s.OptimizationLevel == 2 {
		return 6
	}
	return 15
}

// DefaultSettings returns the default compiler settings.
//
//golean:export
func DefaultSettings() Settings { return Settings{OptimizationLevel: 1} }
