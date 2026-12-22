//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph"
	"log"
)

func main() {
	if err := graph.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
