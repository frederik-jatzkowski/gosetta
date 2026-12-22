//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantexpressions"
)

func main() {
	if err := constantexpressions.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
