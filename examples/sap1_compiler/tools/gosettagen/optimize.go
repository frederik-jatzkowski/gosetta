//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize"
)

func main() {
	if err := optimize.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
