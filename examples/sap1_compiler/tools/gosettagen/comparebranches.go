//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/comparebranches"
)

func main() {
	if err := comparebranches.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
