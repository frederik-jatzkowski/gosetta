//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered"
)

func main() {
	if err := numbered.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
