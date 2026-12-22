//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/deadaccumulator/internal/eliminate"
)

func main() {
	if err := eliminate.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
