//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability"
	"log"
)

func main() {
	if err := reachability.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
