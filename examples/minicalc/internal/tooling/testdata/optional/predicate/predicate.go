package predicate

import "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"

//golean:export
func Enabled(settings build.Settings) bool {
	return settings.ShouldEliminateDeadCode()
}
