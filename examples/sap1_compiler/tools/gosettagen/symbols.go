//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/symbols"
	"log"
)

func main() {
	if err := symbols.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
