//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics"
	"log"
)

func main() {
	if err := semantics.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
