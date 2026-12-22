//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/compactbranches/internal/compact"
)

func main() {
	if err := compact.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
