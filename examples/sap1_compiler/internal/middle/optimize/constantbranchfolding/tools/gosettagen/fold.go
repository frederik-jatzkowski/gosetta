//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding/internal/fold"
)

func main() {
	if err := fold.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
