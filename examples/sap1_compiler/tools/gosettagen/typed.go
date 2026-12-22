//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typed"
	"log"
)

func main() {
	if err := typed.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
