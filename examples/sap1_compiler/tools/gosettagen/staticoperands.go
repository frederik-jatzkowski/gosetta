//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/staticoperands"
)

func main() {
	if err := staticoperands.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
