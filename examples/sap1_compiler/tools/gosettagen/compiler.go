//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/compiler"
	"log"
)

func main() {
	if err := compiler.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
