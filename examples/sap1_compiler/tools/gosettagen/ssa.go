//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"log"
)

func main() {
	if err := ssa.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
