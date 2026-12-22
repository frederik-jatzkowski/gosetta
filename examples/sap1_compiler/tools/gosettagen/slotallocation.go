//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/slotallocation"
)

func main() {
	if err := slotallocation.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
