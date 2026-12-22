//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"log"
)

func main() {
	if err := typedir.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
