package project_test

import (
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/specload/spectest"
)

func TestProjectionSpecChecksCollectors(t *testing.T) { spectest.Run(t, "testdata/specs", ".") }
