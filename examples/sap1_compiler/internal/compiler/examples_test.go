package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
)

func TestOptimizationExamples(t *testing.T) {
	tests := []struct {
		name                      string
		want                      []byte
		mustFitWithFolding        bool
		mustFitWithStaticOperands bool
	}{
		{"alternating-branch-values", []byte{10, 20, 10, 30}, false, false},
		{"constant-branch-pruning", []byte{7}, false, false},
		{"copies-across-a-branch", []byte{21}, true, false},
		{"early-return-from-loop", []byte{0, 1, 2, 42}, false, true},
		{"entry-initialized-countdown", []byte{4, 3, 2, 1}, false, true},
		{"loop-carried-swap", []byte{2, 9, 2, 9, 2}, false, false},
		{"nested-loop-grid", []byte{0, 1, 1, 2, 2, 3}, false, false},
		{"overwritten-assignments", []byte{7, 8}, false, false},
		{"sequential-temporaries", []byte{11, 20, 33}, true, false},
		{"wrapping-byte-arithmetic", []byte{0, 255, 14, 31}, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("..", "..", "testdata", tt.name+".sap"))
			if err != nil {
				t.Fatal(err)
			}
			for _, settings := range []build.Settings{
				{OptimizationLevel: 0},
				{OptimizationLevel: 1},
				{OptimizationLevel: 2},
				{OptimizationLevel: 2, DisableConstantExpressionFolding: true},
				{OptimizationLevel: 2, DisableStaticOperands: true},
			} {
				name := fmt.Sprintf("O%d", settings.OptimizationLevel)
				if settings.DisableConstantExpressionFolding {
					name += "_without_constant_folding"
				}
				if settings.DisableStaticOperands {
					name += "_without_static_operands"
				}
				t.Run(name, func(t *testing.T) {
					listing := compileListingWithSettings(t, settings, source)
					program := readListing(t, listing)
					got, halted, _ := program.execute(10000)
					if !halted || !slices.Equal(got, tt.want) {
						t.Fatalf("output %v, halted %v, want %v and halt\n%s", got, halted, tt.want, listing)
					}
					if settings.ShouldFoldConstantExpressions() && tt.mustFitWithFolding && len(program.code)+len(program.data) > 16 {
						t.Fatalf("constant folding should make this example fit in 16 bytes")
					}
					if settings.ShouldUseStaticOperands() && tt.mustFitWithStaticOperands && len(program.code)+len(program.data) > 16 {
						t.Fatalf("static operands should make this example fit in 16 bytes")
					}
					t.Logf("%d bytes (%d instructions and %d data bytes)",
						len(program.code)+len(program.data), len(program.code), len(program.data))
				})
			}
		})
	}
}
