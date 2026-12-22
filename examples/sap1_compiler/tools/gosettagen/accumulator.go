//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/accumulator"
)

func main() {
	if err := accumulator.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
