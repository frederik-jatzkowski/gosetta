//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/slotallocation/late"
)

func main() {
	if err := late.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
