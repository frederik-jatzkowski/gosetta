//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/edgetransfers"
)

func main() {
	if err := edgetransfers.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
