//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/deadaccumulator"
)

func main() {
	if err := deadaccumulator.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
