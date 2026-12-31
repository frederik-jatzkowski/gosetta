package reachability_test

import (
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/specload/spectest"
)

func TestAnalysisSpecRequiresSelectedGraphAndModeledEntries(t *testing.T) {
	spectest.Run(t, "testdata/specs", ".")
}
