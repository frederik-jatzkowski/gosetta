//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance"
	"log"
)

func main() {
	if err := dominance.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
