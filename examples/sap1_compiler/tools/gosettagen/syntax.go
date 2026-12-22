//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend/syntax"
	"log"
)

func main() {
	if err := syntax.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
