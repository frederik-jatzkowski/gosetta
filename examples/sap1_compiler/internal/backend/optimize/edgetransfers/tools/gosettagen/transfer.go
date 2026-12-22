//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/edgetransfers/internal/transfer"
)

func main() {
	if err := transfer.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
