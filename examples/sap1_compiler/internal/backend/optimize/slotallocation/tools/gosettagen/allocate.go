//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/slotallocation/internal/allocate"
)

func main() {
	if err := allocate.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
