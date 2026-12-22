//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/tree"
	"log"
)

func main() {
	if err := resolvedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
