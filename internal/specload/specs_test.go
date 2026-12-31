package specload_test

import (
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/specload/spectest"
)

func TestSpecs(t *testing.T) { spectest.Run(t, "testdata/specs", "") }
