//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding"
)

func main() {
	if err := constantbranchfolding.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
