//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/copypropagation/internal/propagate"
)

func main() {
	if err := propagate.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
