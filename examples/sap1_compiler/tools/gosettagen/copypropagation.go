//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/copypropagation"
)

func main() {
	if err := copypropagation.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
