//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/parser"
	"log"
)

func main() {
	if err := parser.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
