//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints"
	"log"
)

func main() {
	if err := hints.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
