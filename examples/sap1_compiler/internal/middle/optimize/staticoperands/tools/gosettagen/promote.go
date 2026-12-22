//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/staticoperands/internal/promote"
)

func main() {
	if err := promote.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
