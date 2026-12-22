//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/compactbranches"
)

func main() {
	if err := compactbranches.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
