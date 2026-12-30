//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/tree"
)

func main() {
	if err := numberedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
