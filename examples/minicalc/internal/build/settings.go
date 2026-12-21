package build

// Settings contains the compiler-wide build configuration.
type Settings struct{}

// DefaultSettings returns the default compiler settings.
//
//golean:export
func DefaultSettings() Settings { return Settings{} }
