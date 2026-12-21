package predicate

import "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"

//golean:export
func Enabled(settings build.Settings) bool {
	return settings.ShouldEliminateDeadCode()
}

//golean:export
func OneRound(settings build.Settings) uint {
	if settings.OptimizationLevel == 0 {
		return 0
	}
	return 1
}

//golean:export
func RepeatLimit(settings build.Settings) uint {
	if settings.OptimizationLevel == 0 {
		return 0
	}
	return 5
}
